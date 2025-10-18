package distributed

import (
	"context"
	"time"
	
	"github.com/K1la/gogrep/internal/grep"
)

// Task представляет задачу для обработки на сервере
type Task struct {
	ID          string   `json:"id"`
	Pattern     string   `json:"pattern"`
	Options     grep.Options  `json:"options"`
	Data        []string `json:"data"`
	StartLine   int      `json:"start_line"`
	EndLine     int      `json:"end_line"`
	ServerID    string   `json:"server_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// Result представляет результат обработки задачи
type Result struct {
	TaskID      string       `json:"task_id"`
	ServerID    string       `json:"server_id"`
	OutputLines []grep.OutputLine `json:"output_lines"`
	MatchCount  int          `json:"match_count"`
	ProcessedAt time.Time    `json:"processed_at"`
	Error       string       `json:"error,omitempty"`
}

// QuorumConfig конфигурация кворума
type QuorumConfig struct {
	TotalServers int `json:"total_servers"`
	Required     int `json:"required"` // N/2+1
}

// ServerInfo информация о сервере
type ServerInfo struct {
	ID        string    `json:"id"`
	Address   string    `json:"address"`
	Status    string    `json:"status"` // "active", "inactive", "failed"
	LastSeen  time.Time `json:"last_seen"`
	Load      int       `json:"load"` // количество активных задач
}

// CoordinatorConfig конфигурация координатора
type CoordinatorConfig struct {
	ListenAddress string        `json:"listen_address"`
	Servers       []ServerInfo  `json:"servers"`
	Quorum        QuorumConfig  `json:"quorum"`
	Timeout       time.Duration `json:"timeout"`
}

// DistributedGrepService интерфейс для распределенного grep сервиса
type DistributedGrepService interface {
	// ProcessTask обрабатывает задачу на сервере
	ProcessTask(ctx context.Context, task Task) (*Result, error)
	
	// RegisterServer регистрирует сервер в системе
	RegisterServer(ctx context.Context, server ServerInfo) error
	
	// GetServerStatus возвращает статус сервера
	GetServerStatus(ctx context.Context, serverID string) (*ServerInfo, error)
	
	// HealthCheck проверка здоровья сервера
	HealthCheck(ctx context.Context) error
}

// CoordinatorService интерфейс для координатора
type CoordinatorService interface {
	// DistributeTask распределяет задачу между серверами
	DistributeTask(ctx context.Context, pattern string, data []string, options grep.Options) ([]Result, error)
	
	// RegisterServer регистрирует новый сервер
	RegisterServer(ctx context.Context, server ServerInfo) error
	
	// UnregisterServer отменяет регистрацию сервера
	UnregisterServer(ctx context.Context, serverID string) error
	
	// GetServers возвращает список активных серверов
	GetServers(ctx context.Context) ([]ServerInfo, error)
	
	// WaitForQuorum ждет достижения кворума
	WaitForQuorum(ctx context.Context, taskID string) ([]Result, error)
}
