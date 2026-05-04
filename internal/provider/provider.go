package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bai-relay/internal/model"
)

// Manager 多 AI 提供商管理器
type Manager struct {
	mu        sync.RWMutex
	providers map[string]*Client
	roundRobin map[string]int
}

// Client AI 提供商客户端
type Client struct {
	config   model.ProviderConfig
	models   []string
	client   *http.Client
}

// NewManager 创建管理器
func NewManager() *Manager {
	return &Manager{
		providers:  make(map[string]*Client),
		roundRobin: make(map[string]int),
	}
}

// AddProvider 添加提供商
func (m *Manager) AddProvider(cfg model.ProviderConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	models := strings.Split(cfg.Models, ",")
	for i := range models {
		models[i] = strings.TrimSpace(models[i])
	}

	m.providers[cfg.Name] = &Client{
		config: cfg,
		models: models,
		client: &http.Client{
			Timeout: 5 * time.Minute,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
	m.roundRobin[cfg.Name] = 0
}

// GetClientForModel 获取可处理指定模型的提供商
func (m *Manager) GetClientForModel(modelName string) *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var candidates []*Client
	for _, c := range m.providers {
		if !c.config.Enabled {
			continue
		}
		for _, m := range c.models {
			if m == modelName || m == "*" {
				candidates = append(candidates, c)
				break
			}
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// 简单轮询
	idx := m.roundRobin[modelName] % len(candidates)
	m.roundRobin[modelName] = idx + 1
	return candidates[idx]
}

// Name 获取提供商名称
func (c *Client) Name() string {
	return c.config.Name
}

// ListModels 列出所有可用模型
func (m *Manager) ListModels() []map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []map[string]interface{}
	seen := make(map[string]bool)

	for _, c := range m.providers {
		if !c.config.Enabled {
			continue
		}
		for _, modelName := range c.models {
			if modelName == "*" {
				continue
			}
			if !seen[modelName] {
				result = append(result, map[string]interface{}{
					"id":     modelName,
					"object": "model",
					"owned_by": c.config.Name,
				})
				seen[modelName] = true
			}
		}
	}
	return result
}

// Chat 转发聊天请求
func (c *Client) Chat(req model.ChatRequest) (*model.ChatResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.config.BaseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("provider returned %d: %s", resp.StatusCode, string(respBody))
	}

	// 标准 OpenAI 响应直接返回
	var chatResp model.ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	// 有些提供商返回不同格式，尝试适配
	if chatResp.ID == "" {
		return adaptResponse(respBody, req.Model)
	}

	return &chatResp, nil
}

// adaptResponse 适配非标准响应格式
func adaptResponse(data []byte, modelName string) (*model.ChatResponse, error) {
	// 尝试解析为通用格式
	var generic map[string]interface{}
	if err := json.Unmarshal(data, &generic); err != nil {
		return nil, fmt.Errorf("parse generic: %w", err)
	}

	resp := &model.ChatResponse{
		ID:      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   modelName,
	}

	// 尝试提取 choices
	if choices, ok := generic["choices"].([]interface{}); ok && len(choices) > 0 {
		for i, c := range choices {
			choice, _ := c.(map[string]interface{})
			msg := model.Message{Role: "assistant"}

			if delta, ok := choice["delta"].(map[string]interface{}); ok {
				msg.Content, _ = delta["content"].(string)
				if r, ok := delta["role"].(string); ok {
					msg.Role = r
				}
			}
			if m, ok := choice["message"].(map[string]interface{}); ok {
				msg.Content, _ = m["content"].(string)
				if r, ok := m["role"].(string); ok {
					msg.Role = r
				}
			}

			reason, _ := choice["finish_reason"].(string)
			resp.Choices = append(resp.Choices, model.Choice{
				Index:        i,
				Message:      msg,
				FinishReason: reason,
			})
		}
	}

	// 提取 usage
	if usage, ok := generic["usage"].(map[string]interface{}); ok {
		resp.Usage.PromptTokens = int(usage["prompt_tokens"].(float64))
		resp.Usage.CompletionTokens = int(usage["completion_tokens"].(float64))
		resp.Usage.TotalTokens = int(usage["total_tokens"].(float64))
	}

	return resp, nil
}
