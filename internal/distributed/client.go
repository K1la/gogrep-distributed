package distributed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/K1la/gogrep/internal/grep"
)

// Client представляет клиент для распределенного grep
type Client struct {
	coordinatorAddr string
	timeout         time.Duration
	httpClient      *http.Client
}

// NewClient создает новый клиент
func NewClient(coordinatorAddr string, timeout time.Duration) *Client {
	return &Client{
		coordinatorAddr: coordinatorAddr,
		timeout:         timeout,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// SearchResult представляет результат поиска
type SearchResult struct {
	OutputLines     []grep.OutputLine `json:"output_lines"`
	TotalMatchCount int               `json:"total_match_count"`
	SuccessfulServers int             `json:"successful_servers"`
	TotalServers    int               `json:"total_servers"`
	QuorumAchieved  bool              `json:"quorum_achieved"`
}

// Search выполняет распределенный поиск
func (c *Client) Search(pattern string, data []string, options grep.Options) (*SearchResult, error) {
	// Подготавливаем запрос
	request := map[string]interface{}{
		"pattern": pattern,
		"data":    data,
		"options": options,
	}

	// Отправляем запрос координатору
	url := fmt.Sprintf("http://%s/distribute", c.coordinatorAddr)
	
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("coordinator returned status %d: %s", resp.StatusCode, string(body))
	}

	// Декодируем ответ
	var result SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	// Проверяем, достигнут ли кворум
	if !result.QuorumAchieved {
		return nil, fmt.Errorf("quorum not achieved: %d/%d servers responded", result.SuccessfulServers, result.TotalServers)
	}

	return &result, nil
}

// GetServers возвращает список активных серверов
func (c *Client) GetServers() ([]ServerInfo, error) {
	url := fmt.Sprintf("http://%s/servers", c.coordinatorAddr)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get servers: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coordinator returned status %d", resp.StatusCode)
	}

	var servers []ServerInfo
	if err := json.NewDecoder(resp.Body).Decode(&servers); err != nil {
		return nil, fmt.Errorf("failed to decode servers: %v", err)
	}

	return servers, nil
}

// HealthCheck проверяет доступность координатора
func (c *Client) HealthCheck() error {
	url := fmt.Sprintf("http://%s/servers", c.coordinatorAddr)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("coordinator not available: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("coordinator returned status %d", resp.StatusCode)
	}

	return nil
}
