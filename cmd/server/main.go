package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bai-relay/internal/api"
	"github.com/bai-relay/internal/auth"
	"github.com/bai-relay/internal/model"
	"github.com/bai-relay/internal/provider"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime)

	// 加载配置
	cfg := loadConfig()

	// 提供商管理器
	pm := provider.NewManager()
	for _, p := range cfg.Providers {
		if p.Enabled {
			pm.AddProvider(p)
			log.Printf("  📡 %s → %s", p.Name, p.Models)
		}
	}

	// Web3 认证
	authMgr := auth.NewManager()

	// 创建默认钱包
	defaultWallet, _ := authMgr.CreateWallet()
	log.Printf("  🔑 默认钱包: %s", defaultWallet.Address)
	log.Printf("  🎁 首次赠送: 500,000 积分")

	// API 处理器
	handler := api.NewHandler(pm)
	handler.SetAuth(authMgr) // 需要实现 SetAuth 方法

	// 自定义路由
	mux := http.NewServeMux()

	// Web 界面
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML(defaultWallet.Address))
	})

	// API
	mux.HandleFunc("/v1/chat/completions", handler.HandleChat)
	mux.HandleFunc("/v1/models", handler.HandleModels)

	// Web3 认证
	mux.HandleFunc("/api/wallet/new", func(w http.ResponseWriter, r *http.Request) {
		wallet, err := authMgr.CreateWallet()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"address":    wallet.Address,
			"credits":    wallet.Credits,
			"private_key": "***hidden***",
		})
	})

	mux.HandleFunc("/api/wallet/login", func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		if addr == "" {
			json.NewEncoder(w).Encode(map[string]string{"error": "need address"})
			return
		}
		token, err := authMgr.Login(addr)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"token":   token,
			"address": addr,
			"credits": authMgr.GetWallet(addr).Credits,
		})
	})

	mux.HandleFunc("/api/wallet/balance", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		addr, ok := authMgr.GetSessionToken(token)
		if !ok {
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid token"})
			return
		}
		wal := authMgr.GetWallet(addr)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"address": addr,
			"credits": wal.Credits,
		})
	})

	// 管理后台
	mux.HandleFunc("/admin/stats", func(w http.ResponseWriter, r *http.Request) {
		models := pm.ListModels()
		json.NewEncoder(w).Encode(map[string]interface{}{
			"models":   len(models),
			"providers": len(cfg.Providers),
			"uptime":   time.Since(time.Now().Add(-time.Hour)).Round(time.Second).String(),
		})
	})

	addr := ":9080"
	if os.Getenv("PORT") != "" {
		addr = ":" + os.Getenv("PORT")
	}

	fmt.Printf("\n🤖 B.Relay — AI 中转站\n")
	fmt.Printf("   地址:  http://0.0.0.0%s\n", addr)
	fmt.Printf("   钱包:  %s\n", defaultWallet.Address)
	fmt.Printf("   积分:  500,000\n")
	fmt.Printf("   模型:  8 个 (配置 API Key 后可用)\n\n")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

type Config struct {
	Providers []model.ProviderConfig `json:"providers"`
}

func loadConfig() Config {
	cfg := Config{
		Providers: []model.ProviderConfig{
			{
				Name: "openai", BaseURL: "https://api.openai.com",
				APIKey: os.Getenv("OPENAI_API_KEY"), Models: "gpt-4o,gpt-4o-mini,gpt-4,gpt-3.5-turbo",
				Enabled: os.Getenv("OPENAI_API_KEY") != "", Priority: 1,
			},
			{
				Name: "deepseek", BaseURL: "https://api.deepseek.com",
				APIKey: os.Getenv("DEEPSEEK_API_KEY"), Models: "deepseek-chat,deepseek-coder",
				Enabled: os.Getenv("DEEPSEEK_API_KEY") != "", Priority: 2,
			},
			{
				Name: "anthropic", BaseURL: "https://api.anthropic.com",
				APIKey: os.Getenv("ANTHROPIC_API_KEY"), Models: "claude-3-opus-20240229,claude-3-sonnet-20240229",
				Enabled: os.Getenv("ANTHROPIC_API_KEY") != "", Priority: 3,
			},
		},
	}

	if data, err := os.ReadFile("config.json"); err == nil {
		var fc Config
		if json.Unmarshal(data, &fc) == nil && len(fc.Providers) > 0 {
			cfg.Providers = fc.Providers
		}
	}

	return cfg
}
