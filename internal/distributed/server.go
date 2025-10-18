package distributed

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/K1la/gogrep/internal/grep"
)

// Server представляет серверный узел для обработки задач grep
type Server struct {
	ID          string
	Address     string
	coordinator string
	server      *http.Server
	mu          sync.RWMutex
	activeTasks map[string]Task
	load        int
	status      string
	lastSeen    time.Time
}

// NewServer создает новый сервер
func NewServer(id, address, coordinator string) *Server {
	return &Server{
		ID:          id,
		Address:     address,
		coordinator: coordinator,
		activeTasks: make(map[string]Task),
		status:      "active",
		lastSeen:    time.Now(),
	}
}

// Start запускает сервер
func (s *Server) Start() error {
	mux := http.NewServeMux()
	
	// Регистрация обработчиков
	mux.HandleFunc("/process", s.handleProcessTask)
	mux.HandleFunc("/health", s.handleHealthCheck)
	mux.HandleFunc("/status", s.handleStatus)
	mux.HandleFunc("/register", s.handleRegister)
	
	s.server = &http.Server{
		Addr:    s.Address,
		Handler: mux,
	}
	
	log.Printf("Server %s starting on %s", s.ID, s.Address)
	
	// Регистрируемся у координатора
	if err := s.registerWithCoordinator(); err != nil {
		log.Printf("Failed to register with coordinator: %v", err)
	}
	
	return s.server.ListenAndServe()
}

// Stop останавливает сервер
func (s *Server) Stop(ctx context.Context) error {
	s.mu.Lock()
	s.status = "inactive"
	s.mu.Unlock()
	
	return s.server.Shutdown(ctx)
}

// handleProcessTask обрабатывает задачу grep
func (s *Server) handleProcessTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var task Task
	if err := decodeJSON(r.Body, &task); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	// Добавляем задачу в активные
	s.mu.Lock()
	s.activeTasks[task.ID] = task
	s.load++
	s.mu.Unlock()
	
	// Обрабатываем задачу
	result, err := s.processTask(context.Background(), task)
	if err != nil {
		s.mu.Lock()
		delete(s.activeTasks, task.ID)
		s.load--
		s.mu.Unlock()
		
		http.Error(w, fmt.Sprintf("Task processing failed: %v", err), http.StatusInternalServerError)
		return
	}
	
	// Удаляем задачу из активных
	s.mu.Lock()
	delete(s.activeTasks, task.ID)
	s.load--
	s.mu.Unlock()
	
	// Отправляем результат
	if err := encodeJSON(w, result); err != nil {
		log.Printf("Failed to encode result: %v", err)
	}
}

// handleHealthCheck проверка здоровья сервера
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	status := s.status
	load := s.load
	s.mu.RUnlock()
	
	response := map[string]interface{}{
		"status": status,
		"load":   load,
		"time":   time.Now(),
	}
	
	if err := encodeJSON(w, response); err != nil {
		log.Printf("Failed to encode health check: %v", err)
	}
}

// handleStatus возвращает статус сервера
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	info := ServerInfo{
		ID:       s.ID,
		Address:  s.Address,
		Status:   s.status,
		LastSeen: s.lastSeen,
		Load:     s.load,
	}
	
	if err := encodeJSON(w, info); err != nil {
		log.Printf("Failed to encode status: %v", err)
	}
}

// handleRegister обрабатывает регистрацию сервера
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var server ServerInfo
	if err := decodeJSON(r.Body, &server); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	// Обновляем информацию о сервере
	s.mu.Lock()
	s.lastSeen = time.Now()
	s.mu.Unlock()
	
	w.WriteHeader(http.StatusOK)
}

// processTask выполняет grep на части данных
func (s *Server) processTask(ctx context.Context, task Task) (*Result, error) {
	// Создаем matcher для паттерна
	matcher, err := grep.CompileMatcher(task.Pattern, task.Options.Fixed, task.Options.IgnoreCase)
	if err != nil {
		return nil, fmt.Errorf("failed to compile matcher: %v", err)
	}
	
	// Выполняем grep на части данных
	output, matchCount, err := grep.Grep(task.Data, matcher, task.Options)
	if err != nil {
		return nil, fmt.Errorf("grep failed: %v", err)
	}
	
	// Корректируем индексы строк с учетом смещения
	for i := range output {
		output[i].Index += task.StartLine
	}
	
	return &Result{
		TaskID:      task.ID,
		ServerID:    s.ID,
		OutputLines: output,
		MatchCount:  matchCount,
		ProcessedAt: time.Now(),
	}, nil
}

// registerWithCoordinator регистрирует сервер у координатора
func (s *Server) registerWithCoordinator() error {
	serverInfo := ServerInfo{
		ID:       s.ID,
		Address:  s.Address,
		Status:   "active",
		LastSeen: time.Now(),
		Load:     0,
	}
	
	// Отправляем POST запрос на координатор
	client := &http.Client{Timeout: 5 * time.Second}
	url := fmt.Sprintf("http://%s/register", s.coordinator)
	
	return postJSONSimple(client, url, serverInfo)
}

// GetLoad возвращает текущую нагрузку сервера
func (s *Server) GetLoad() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.load
}

// GetStatus возвращает статус сервера
func (s *Server) GetStatus() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}
