package model

// ChatRequest OpenAI 兼容的聊天请求
type ChatRequest struct {
	Model       string          `json:"model"`
	Messages    []Message       `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	TopP        float64         `json:"top_p,omitempty"`
	N           int             `json:"n,omitempty"`
	Stop        []string        `json:"stop,omitempty"`
	User        string          `json:"user,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

// ChatResponse OpenAI 兼容的聊天响应
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// AIProvider 配置
type ProviderConfig struct {
	Name     string `json:"name"`
	BaseURL  string `json:"base_url"`
	APIKey   string `json:"api_key"`
	Models   string `json:"models"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
}

// APIKey 用户 API 密钥
type APIKey struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Quota      int64  `json:"quota"`
	Used       int64  `json:"used"`
	RateLimit  int    `json:"rate_limit"`
	Enabled    bool   `json:"enabled"`
	CreatedAt  int64  `json:"created_at"`
}

// LogEntry 请求日志
type LogEntry struct {
	ID         string `json:"id"`
	APIKey     string `json:"api_key"`
	Model      string `json:"model"`
	Provider   string `json:"provider"`
	PromptTokens  int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens int   `json:"total_tokens"`
	Duration   int64  `json:"duration_ms"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
	CreatedAt  int64  `json:"created_at"`
}
