package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bai-relay/internal/model"
	"github.com/bai-relay/internal/provider"
)

// Handler API 请求处理器
type Handler struct {
	auth interface{} // Web3 auth manager
	provider *provider.Manager
	apiKeys  map[string]*model.APIKey
	mu       sync.RWMutex
	logs     []model.LogEntry
	logMu    sync.Mutex
	startTime time.Time
}

// NewHandler 创建 Handler
func NewHandler(pm *provider.Manager) *Handler {
	h := &Handler{
		provider:  pm,
		apiKeys:   make(map[string]*model.APIKey),
		startTime: time.Now(),
	}

	// 默认管理密钥
	h.AddAPIKey(model.APIKey{
		Key:     "sk-admin",
		Name:    "Admin Key",
		Quota:   1 << 60,
		Enabled: true,
	})

	return h
}

// AddAPIKey 添加 API 密钥
func (h *Handler) AddAPIKey(key model.APIKey) {
	h.mu.Lock()
	defer h.mu.Unlock()
	key.CreatedAt = time.Now().Unix()
	h.apiKeys[key.Key] = &key
}

// validateKey 验证 API 密钥并返回配额信息
func (h *Handler) validateKey(authHeader string) *model.APIKey {
	if authHeader == "" {
		return nil
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	h.mu.RLock()
	defer h.mu.RUnlock()

	key, ok := h.apiKeys[token]
	if !ok || !key.Enabled {
		return nil
	}
	if key.Used >= key.Quota {
		return nil
	}
	return key
}

// addLog 添加日志
func (h *Handler) addLog(entry model.LogEntry) {
	h.logMu.Lock()
	defer h.logMu.Unlock()
	h.logs = append(h.logs, entry)
	if len(h.logs) > 10000 {
		h.logs = h.logs[len(h.logs)-5000:]
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handleRoot)
	mux.HandleFunc("/v1/chat/completions", h.handleChat)
	mux.HandleFunc("/v1/models", h.handleModels)
	mux.HandleFunc("/admin/keys", h.handleAdminKeys)
	mux.HandleFunc("/admin/stats", h.handleAdminStats)
	mux.HandleFunc("/admin/logs", h.handleAdminLogs)
}

func jsonResp(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

var htmlPage = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>B.Relay · AI 中转站</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif;background:#060a10;color:#e6edf3}
.nav{background:linear-gradient(135deg,#0d1a2b,#1a0d2b);padding:1rem 2rem;display:flex;align-items:center;gap:1rem;flex-wrap:wrap;border-bottom:1px solid #1a2a3a}
.nav h1{font-size:1.3rem;font-weight:700}
.nav h1 .brand{background:linear-gradient(135deg,#10a37f,#58a6ff,#f778ba);-webkit-background-clip:text;-webkit-text-fill-color:transparent;background-clip:text}
.badge{background:#1a2a3a;padding:0.2rem 0.7rem;border-radius:999px;font-size:0.72rem;color:#8b949e}
.nav-right{margin-left:auto;display:flex;gap:0.75rem;align-items:center}
.container{max-width:1000px;margin:0 auto;padding:2rem}
.hero{text-align:center;padding:3rem 1rem 2rem}
.hero h2{font-size:2rem;font-weight:700;margin-bottom:0.5rem;background:linear-gradient(135deg,#10a37f,#58a6ff);-webkit-background-clip:text;-webkit-text-fill-color:transparent;background-clip:text}
.hero p{color:#8b949e;max-width:600px;margin:0 auto}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:1rem;margin-bottom:2rem}
.card{background:#0d1a2b;border:1px solid #1a2a3a;border-radius:12px;padding:1.5rem;transition:border-color 0.2s}
.card:hover{border-color:#10a37f40}
.card .val{font-size:1.8rem;font-weight:700;color:#10a37f;font-family:'SF Mono',monospace}
.card .lbl{font-size:0.7rem;color:#586b7a;text-transform:uppercase;letter-spacing:0.05em;margin-bottom:0.3rem}
.section-title{font-size:0.85rem;color:#8b949e;margin-bottom:0.75rem;text-transform:uppercase;letter-spacing:0.05em}
.code-block{background:#060a10;padding:1rem;border-radius:8px;font-family:'SF Mono',monospace;font-size:0.8rem;border:1px solid #1a2a3a;color:#8b949e;margin:0.5rem 0;overflow-x:auto;line-height:1.6}
.code-block .hl{color:#10a37f}
.code-block .cm{color:#586b7a}
table{width:100%;border-collapse:collapse;font-size:0.82rem}
th,td{padding:0.5rem 0.75rem;text-align:left;border-bottom:1px solid #1a2a3a}
th{color:#586b7a;font-size:0.7rem;text-transform:uppercase;background:#060a10}
tr:hover{background:#0d1a2b40}
.online{color:#3fb950}
.footer{text-align:center;padding:2rem;color:#586b7a;font-size:0.8rem}
.api-key-box{background:linear-gradient(135deg,#0d1a2b,#1a0d2b);border:1px solid #10a37f30;border-radius:12px;padding:1.5rem;margin-bottom:2rem}
.api-key-box .key-display{font-family:'SF Mono',monospace;font-size:1.1rem;color:#10a37f;background:#060a10;padding:0.75rem 1rem;border-radius:8px;border:1px solid #1a2a3a;margin:0.5rem 0;word-break:break-all}
@media(max-width:600px){.container{padding:1rem}.grid{grid-template-columns:1fr 1fr}.hero h2{font-size:1.5rem}}
</style></head>
<body>
<div class="nav">
<h1><span class="brand">B</span>.Relay</h1>
<span class="badge">🔥 新用户 500,000 积分</span>
<span class="badge" id="modelCount">0 模型</span>
<span class="badge" id="reqCount">0 请求</span>
<div class="nav-right"><span class="badge" style="background:#3fb95020;color:#3fb950" id="statusBadge">● 运行中</span></div>
</div>
<div class="container">
<div class="hero">
<h2>⚡ 一个 API Key，调用所有模型</h2>
<p>兼容 OpenAI API 格式 · 多模型聚合 · 用量监控 · 即开即用</p>
</div>
<div class="api-key-box">
<div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:0.5rem">
<span style="font-size:0.85rem;color:#8b949e">🔑 你的 API Key</span>
<span style="font-size:0.72rem;color:#586b7a">积分: <b style="color:#fdcb6e" id="quotaDisplay">500,000</b></span>
</div>
<div class="key-display">sk-admin</div>
</div>
<div class="grid">
<div class="card"><div class="lbl">可用模型</div><div class="val" id="totalModels">0</div></div>
<div class="card"><div class="lbl">已处理请求</div><div class="val" id="totalReqs">0</div></div>
<div class="card"><div class="lbl">消耗 Token</div><div class="val" id="totalTokens">0</div></div>
<div class="card"><div class="lbl">可用积分</div><div class="val" style="color:#fdcb6e" id="quotaVal">500K</div></div>
</div>
<div class="section-title">📋 可用模型</div>
<table><thead><tr><th>模型</th><th>提供商</th><th>状态</th></tr></thead>
<tbody id="modelsBody"></tbody></table>
<br>
<div class="section-title">🔌 快速接入</div>
<div class="code-block">
<span class="cm"># 使用 curl 调用</span><br>
curl https://49.13.83.161:9080/v1/chat/completions \<br>
&nbsp;&nbsp;-H <span class="hl">"Authorization: Bearer sk-admin"</span> \<br>
&nbsp;&nbsp;-H <span class="hl">"Content-Type: application/json"</span> \<br>
&nbsp;&nbsp;-d '{<br>
&nbsp;&nbsp;&nbsp;&nbsp;"model": "gpt-4o-mini",<br>
&nbsp;&nbsp;&nbsp;&nbsp;"messages": [{"role": "user", "content": "你好"}]<br>
&nbsp;&nbsp;}'
</div>
<div class="section-title">📡 最近请求</div>
<table><thead><tr><th>模型</th><th>状态</th><th>Token</th><th>耗时</th><th>时间</th></tr></thead>
<tbody id="logsBody"></tbody></table>
</div>
<div class="footer">B.Relay · AI 中转站 · <a style="color:#58a6ff" href="https://github.com/harodggg/ai-relay">GitHub</a></div>
<script>
async function refresh(){
  try{
    const s=await fetch('/admin/stats').then(r=>r.json());
    document.getElementById('totalModels').textContent=s.models;
    document.getElementById('totalReqs').textContent=s.total_requests;
    document.getElementById('totalTokens').textContent=s.total_tokens.toLocaleString();
    document.getElementById('quotaVal').textContent=(s.quota/1000).toFixed(0)+'K';
    document.getElementById('modelCount').textContent=s.models+' 模型';
    document.getElementById('reqCount').textContent=s.total_requests+' 请求';
    if(s.model_list){
      document.getElementById('modelsBody').innerHTML=s.model_list.map(m=>
        '<tr><td>'+m.id+'</td><td>'+m.owned_by+'</td><td class="online">● 可用</td></tr>').join('');
    }
    const l=await fetch('/admin/logs').then(r=>r.json());
    if(l.logs){
      document.getElementById('logsBody').innerHTML=l.logs.slice(0,15).map(e=>{
        const t=new Date(e.created_at*1000);
        const ts=t.getHours().toString().padStart(2,'0')+':'+t.getMinutes().toString().padStart(2,'0')+':'+t.getSeconds().toString().padStart(2,'0');
        return '<tr><td>'+e.model+'</td><td style="color:'+(e.success?'#3fb950':'#f85149')+'">'+(e.success?'✅ 成功':'❌ '+e.error)+'</td><td>'+e.total_tokens+'</td><td>'+e.duration+'ms</td><td style="color:#586b7a;font-size:0.75rem">'+ts+'</td></tr>';
      }).join('');
    }
  }catch(e){}
}
refresh();setInterval(refresh,2000);
</script>
</body>
</html>`

func (h *Handler) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

func (h *Handler) handleModels(w http.ResponseWriter, r *http.Request) {
	models := h.provider.ListModels()
	jsonResp(w, 200, map[string]interface{}{
		"object": "list",
		"data":   models,
	})
}

func (h *Handler) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		jsonResp(w, 405, map[string]string{"error": "method not allowed"})
		return
	}

	// 验证 API Key
	key := h.validateKey(r.Header.Get("Authorization"))
	if key == nil {
		jsonResp(w, 401, map[string]string{"error": "invalid or exhausted API key"})
		return
	}

	var req model.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResp(w, 400, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Model == "" {
		jsonResp(w, 400, map[string]string{"error": "model is required"})
		return
	}

	start := time.Now()

	// 获取提供商
	client := h.provider.GetClientForModel(req.Model)
	if client == nil {
		jsonResp(w, 404, map[string]string{
			"error": fmt.Sprintf("model '%s' not available. Available models: see /v1/models", req.Model),
		})
		return
	}

	// 转发请求
	resp, err := client.Chat(req)
	duration := time.Since(start).Milliseconds()

	logEntry := model.LogEntry{
		ID:        fmt.Sprintf("log_%d", time.Now().UnixNano()),
		APIKey:    fmt.Sprintf("%s...", key.Key[:min(8, len(key.Key))]),
		Model:     req.Model,
		Provider:  client.Name(),
		Duration:  duration,
		CreatedAt: time.Now().Unix(),
	}

	if err != nil {
		logEntry.Success = false
		logEntry.Error = err.Error()
		h.addLog(logEntry)
		log.Printf("❌ [%s] %s: %v", key.Key[:8], req.Model, err)
		jsonResp(w, 502, map[string]string{"error": err.Error()})
		return
	}

	logEntry.Success = true
	logEntry.PromptTokens = resp.Usage.PromptTokens
	logEntry.CompletionTokens = resp.Usage.CompletionTokens
	logEntry.TotalTokens = resp.Usage.TotalTokens
	h.addLog(logEntry)

	// 扣除配额
	h.mu.Lock()
	key.Used += int64(resp.Usage.TotalTokens)
	h.mu.Unlock()

	log.Printf("✅ [%s] %s: %d tokens in %dms",
		key.Key[:min(8, len(key.Key))], req.Model, resp.Usage.TotalTokens, duration)

	jsonResp(w, 200, resp)
}

func min(a, b int) int {
	if a < b { return a }
	return b
}

func (h *Handler) handleAdminKeys(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var keys []map[string]interface{}
	for _, k := range h.apiKeys {
		keys = append(keys, map[string]interface{}{
			"key":     k.Key[:min(12, len(k.Key))] + "...",
			"name":    k.Name,
			"quota":   k.Quota,
			"used":    k.Used,
			"enabled": k.Enabled,
		})
	}
	jsonResp(w, 200, map[string]interface{}{"keys": keys})
}

func (h *Handler) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	h.logMu.Lock()
	defer h.logMu.Unlock()

	var totalTokens int64
	for _, l := range h.logs {
		totalTokens += int64(l.TotalTokens)
	}

	models := h.provider.ListModels()

	jsonResp(w, 200, map[string]interface{}{
		"models":         len(models),
		"model_list":     models,
		"total_requests": len(h.logs),
		"total_tokens":   totalTokens,
		"uptime":         time.Since(h.startTime).Round(time.Second).String(),
	})
}

func (h *Handler) handleAdminLogs(w http.ResponseWriter, r *http.Request) {
	h.logMu.Lock()
	defer h.logMu.Unlock()

	// 返回最近的日志
	n := 50
	if len(h.logs) < n {
		n = len(h.logs)
	}
	recent := make([]model.LogEntry, n)
	copy(recent, h.logs[len(h.logs)-n:])

	// 反转（最新的在前）
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	jsonResp(w, 200, map[string]interface{}{
		"logs": recent,
		"total": len(h.logs),
	})
}



// SetAuth 设置 Web3 认证管理器
func (h *Handler) SetAuth(auth interface{}) {
	h.auth = auth
}

// HandleChat 导出的聊天处理方法
func (h *Handler) HandleChat(w http.ResponseWriter, r *http.Request) {
	h.handleChat(w, r)
}

// HandleModels 导出的模型列表方法
func (h *Handler) HandleModels(w http.ResponseWriter, r *http.Request) {
	h.handleModels(w, r)
}
