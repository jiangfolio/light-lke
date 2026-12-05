package llm

import (
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jiangbyte/light-gozero/common/errorx"
)

// PromptStore 按文件 mtime 热加载 SystemPrompt。
type PromptStore struct {
	path string
	mu   sync.RWMutex
	text string
	mod  time.Time
}

// NewPromptStore 创建并立即加载；路径无效或空内容返回错误。
func NewPromptStore(path string) (*PromptStore, error) {
	p := &PromptStore{path: strings.TrimSpace(path)}
	if p.path == "" {
		return nil, errorx.New(500, "未配置 SystemPromptFile")
	}
	if err := p.reload(); err != nil {
		return nil, err
	}
	return p, nil
}

// Get 返回当前 system prompt（必要时按 mtime 热读）。
func (p *PromptStore) Get() (string, error) {
	if p == nil {
		return "", errorx.New(500, "提示词未初始化")
	}
	info, err := os.Stat(p.path)
	if err != nil {
		return "", errorx.New(500, "提示词文件不可用")
	}
	p.mu.RLock()
	need := info.ModTime().After(p.mod) || p.text == ""
	text := p.text
	p.mu.RUnlock()
	if !need {
		return text, nil
	}
	if err := p.reload(); err != nil {
		return "", err
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.text, nil
}

func (p *PromptStore) reload() error {
	raw, err := os.ReadFile(p.path)
	if err != nil {
		return errorx.New(500, "读取提示词文件失败")
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return errorx.New(500, "提示词文件为空")
	}
	info, err := os.Stat(p.path)
	if err != nil {
		return errorx.New(500, "提示词文件不可用")
	}
	p.mu.Lock()
	p.text = text
	p.mod = info.ModTime()
	p.mu.Unlock()
	return nil
}
