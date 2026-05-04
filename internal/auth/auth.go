package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Wallet struct {
	Address   string `json:"address"`
	Credits   int64  `json:"credits"`
	CreatedAt int64  `json:"created_at"`
}

type Manager struct {
	mu       sync.RWMutex
	wallets  map[string]*Wallet
	sessions map[string]string
}

func NewManager() *Manager {
	return &Manager{
		wallets:  make(map[string]*Wallet),
		sessions: make(map[string]string),
	}
}

func (m *Manager) CreateWallet() (*Wallet, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 20)
	r.Read(b)
	h := sha256.Sum256(b)
	addr := "0x" + hex.EncodeToString(h[12:])

	w := &Wallet{
		Address:   addr,
		Credits:   500000,
		CreatedAt: time.Now().Unix(),
	}

	m.mu.Lock()
	m.wallets[addr] = w
	m.mu.Unlock()

	return w, nil
}

func (m *Manager) Login(address string) (string, error) {
	m.mu.RLock()
	w, ok := m.wallets[address]
	m.mu.RUnlock()

	if !ok {
		w = &Wallet{Address: address, Credits: 500000, CreatedAt: time.Now().Unix()}
		m.mu.Lock()
		m.wallets[address] = w
		m.mu.Unlock()
	}
	_ = w

	token := fmt.Sprintf("bai_%s_%d", address[:8], time.Now().UnixNano())
	m.mu.Lock()
	m.sessions[token] = address
	m.mu.Unlock()
	return token, nil
}

func (m *Manager) GetSessionToken(token string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	addr, ok := m.sessions[token]
	return addr, ok
}

func (m *Manager) GetWallet(address string) *Wallet {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.wallets[address]
}

func (m *Manager) DeductCredits(address string, amount int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wallets[address]
	if !ok || w.Credits < amount {
		return false
	}
	w.Credits -= amount
	return true
}
