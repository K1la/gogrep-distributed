package distributed

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
	
	"github.com/K1la/gogrep/internal/grep"
)

// Coordinator представляет координатор для распределения задач
type Coordinator struct {
	config      CoordinatorConfig
	servers     map[string]ServerInfo
	mu          sync.RWMutex
	server      *http.Server
	taskResults map[string][]Result
	resultMu    sync.RWMutex
}

// NewCoordinator создает новый координатор
func NewCoordinator(config CoordinatorConfig) *Coordinator {
	return &Coordinator{
		config:      config,
		servers:     make(map[string]ServerInfo),
		taskResults: make(map[string][]Result),
	}
}

// Start запускает координатор
func (c *Coordinator) Start() error {
	mux := http.NewServeMux()
	
	// Регистрация обработчиков
	mux.HandleFunc("/distribute", c.handleDistributeTask)
	mux.HandleFunc("/register", c.handleRegisterServer)
	mux.HandleFunc("/unregister", c.handleUnregisterServer)
	mux.HandleFunc("/servers", c.handleGetServers)
	mux.HandleFunc("/result", c.handleSubmitResult)
	mux.HandleFunc("/quorum", c.handleWaitForQuorum)
	
	c.server = &http.Server{
		Addr:    c.config.ListenAddress,
		Handler: mux,
	}
	
	log.Printf("Coordinator starting on %s", c.config.ListenAddress)
	return c.server.ListenAndServe()
}

// Stop останавливает координатор
func (c *Coordinator) Stop(ctx context.Context) error {
	return c.server.Shutdown(ctx)
}

// handleDistributeTask распределяет задачу между серверами
func (c *Coordinator) handleDistributeTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var request struct {
		Pattern string   `json:"pattern"`
		Data    []string `json:"data"`
		Options grep.Options  `json:"options"`
	}
	
	if err := decodeJSON(r.Body, &request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	// Получаем активные серверы
	c.mu.RLock()
	activeServers := c.getActiveServers()
	allServers := make([]ServerInfo, 0, len(c.servers))
	for _, server := range c.servers {
		allServers = append(allServers, server)
	}
	c.mu.RUnlock()
	
	log.Printf("Total servers: %d, Active servers: %d", len(allServers), len(activeServers))
	for _, server := range allServers {
		log.Printf("Server %s: status=%s, lastSeen=%v", server.ID, server.Status, server.LastSeen)
	}
	
	if len(activeServers) == 0 {
		http.Error(w, "No active servers available", http.StatusServiceUnavailable)
		return
	}
	
	// Проверяем кворум
	if len(activeServers) < c.config.Quorum.Required {
		http.Error(w, fmt.Sprintf("Insufficient servers for quorum: %d/%d", len(activeServers), c.config.Quorum.Required), http.StatusServiceUnavailable)
		return
	}
	
	// Распределяем данные между серверами
	taskID := fmt.Sprintf("task_%d", time.Now().UnixNano())
	chunkSize := len(request.Data) / len(activeServers)
	if chunkSize == 0 {
		chunkSize = 1
	}
	
	var tasks []Task
	startLine := 0
	
	for i, server := range activeServers {
		endLine := startLine + chunkSize
		if i == len(activeServers)-1 {
			endLine = len(request.Data) // последний сервер получает все оставшиеся данные
		}
		
		if startLine >= len(request.Data) {
			break
		}
		
		task := Task{
			ID:        fmt.Sprintf("%s_%s", taskID, server.ID),
			Pattern:   request.Pattern,
			Options:   request.Options,
			Data:      request.Data[startLine:endLine],
			StartLine: startLine,
			EndLine:   endLine - 1,
			ServerID:  server.ID,
			CreatedAt: time.Now(),
		}
		
		tasks = append(tasks, task)
		startLine = endLine
	}
	
	// Отправляем задачи серверам
	results := make([]Result, 0, len(tasks))
	client := &http.Client{Timeout: c.config.Timeout}
	
	for _, task := range tasks {
		server := c.getServerByID(task.ServerID)
		if server == nil {
			log.Printf("Server %s not found", task.ServerID)
			continue
		}
		
		url := fmt.Sprintf("http://%s/process", server.Address)
		var result Result
		
		if err := postJSON(client, url, task, &result); err != nil {
			log.Printf("Failed to process task on server %s: %v", server.Address, err)
			result = Result{
				TaskID:      task.ID,
				ServerID:    task.ServerID,
				Error:       err.Error(),
				ProcessedAt: time.Now(),
			}
		}
		
		results = append(results, result)
	}
	
	// Сохраняем результаты
	c.resultMu.Lock()
	c.taskResults[taskID] = results
	c.resultMu.Unlock()
	
	// Объединяем результаты
	finalResult := c.mergeResults(results)
	
	if err := encodeJSON(w, finalResult); err != nil {
		log.Printf("Failed to encode result: %v", err)
	}
}

// handleRegisterServer регистрирует новый сервер
func (c *Coordinator) handleRegisterServer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var server ServerInfo
	if err := decodeJSON(r.Body, &server); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	c.mu.Lock()
	server.LastSeen = time.Now()
	server.Status = "active" // Убеждаемся, что статус активный
	c.servers[server.ID] = server
	c.mu.Unlock()
	
	log.Printf("Server %s registered at %s", server.ID, server.Address)
	w.WriteHeader(http.StatusOK)
}

// handleUnregisterServer отменяет регистрацию сервера
func (c *Coordinator) handleUnregisterServer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var request struct {
		ServerID string `json:"server_id"`
	}
	
	if err := decodeJSON(r.Body, &request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	c.mu.Lock()
	delete(c.servers, request.ServerID)
	c.mu.Unlock()
	
	log.Printf("Server %s unregistered", request.ServerID)
	w.WriteHeader(http.StatusOK)
}

// handleGetServers возвращает список серверов
func (c *Coordinator) handleGetServers(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	servers := make([]ServerInfo, 0, len(c.servers))
	for _, server := range c.servers {
		servers = append(servers, server)
	}
	c.mu.RUnlock()
	
	if err := encodeJSON(w, servers); err != nil {
		log.Printf("Failed to encode servers: %v", err)
	}
}

// handleSubmitResult обрабатывает результат от сервера
func (c *Coordinator) handleSubmitResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var result Result
	if err := decodeJSON(r.Body, &result); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}
	
	// Извлекаем taskID из TaskID (формат: taskID_serverID)
	taskID := result.TaskID
	if idx := len(result.TaskID) - len(result.ServerID) - 1; idx > 0 {
		taskID = result.TaskID[:idx]
	}
	
	c.resultMu.Lock()
	if c.taskResults[taskID] == nil {
		c.taskResults[taskID] = make([]Result, 0)
	}
	c.taskResults[taskID] = append(c.taskResults[taskID], result)
	c.resultMu.Unlock()
	
	w.WriteHeader(http.StatusOK)
}

// handleWaitForQuorum ждет достижения кворума
func (c *Coordinator) handleWaitForQuorum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	taskID := r.URL.Query().Get("task_id")
	if taskID == "" {
		http.Error(w, "task_id parameter required", http.StatusBadRequest)
		return
	}
	
	// Ждем результаты с таймаутом
	timeout := time.After(c.config.Timeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-timeout:
			http.Error(w, "Timeout waiting for quorum", http.StatusRequestTimeout)
			return
		case <-ticker.C:
			c.resultMu.RLock()
			results := c.taskResults[taskID]
			c.resultMu.RUnlock()
			
			if len(results) >= c.config.Quorum.Required {
				finalResult := c.mergeResults(results)
				if err := encodeJSON(w, finalResult); err != nil {
					log.Printf("Failed to encode result: %v", err)
				}
				return
			}
		}
	}
}

// getActiveServers возвращает список активных серверов
func (c *Coordinator) getActiveServers() []ServerInfo {
	var active []ServerInfo
	now := time.Now()
	
	for _, server := range c.servers {
		// Сервер считается активным, если он был виден не более 60 секунд назад
		// и имеет статус "active"
		if server.Status == "active" && now.Sub(server.LastSeen) < 60*time.Second {
			active = append(active, server)
		}
	}
	
	// Сортируем по нагрузке (меньшая нагрузка = выше приоритет)
	sort.Slice(active, func(i, j int) bool {
		return active[i].Load < active[j].Load
	})
	
	return active
}

// getServerByID возвращает сервер по ID
func (c *Coordinator) getServerByID(serverID string) *ServerInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if server, exists := c.servers[serverID]; exists {
		return &server
	}
	return nil
}

// mergeResults объединяет результаты от разных серверов
func (c *Coordinator) mergeResults(results []Result) map[string]interface{} {
	var allOutputLines []grep.OutputLine
	totalMatchCount := 0
	successfulServers := 0
	
	for _, result := range results {
		if result.Error == "" {
			allOutputLines = append(allOutputLines, result.OutputLines...)
			totalMatchCount += result.MatchCount
			successfulServers++
		}
	}
	
	// Сортируем строки по индексу
	sort.Slice(allOutputLines, func(i, j int) bool {
		return allOutputLines[i].Index < allOutputLines[j].Index
	})
	
	return map[string]interface{}{
		"output_lines":      allOutputLines,
		"total_match_count": totalMatchCount,
		"successful_servers": successfulServers,
		"total_servers":     len(results),
		"quorum_achieved":   successfulServers >= c.config.Quorum.Required,
	}
}
