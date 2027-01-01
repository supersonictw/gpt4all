package main

import (
	"strconv"

	"github.com/supersonictw/gpt4all-chat/store"
)

// Settings are the persisted Go-backed application preferences.
// Theme and locale are stored separately in WebView localStorage.
type Settings struct {
	ChatModelPath      string `json:"chatModelPath"`
	EmbeddingModelPath string `json:"embeddingModelPath"`
	ServerPort         int    `json:"serverPort"`
	MaxTokens          int    `json:"maxTokens"`
}

// DefaultSettings returns the factory defaults.
func DefaultSettings() Settings {
	return Settings{ServerPort: 8080, MaxTokens: 256}
}

// SettingsService persists Go-backed settings in the store.
type SettingsService struct {
	store *store.Store
}

// NewSettingsService creates a SettingsService.
func NewSettingsService(st *store.Store) *SettingsService {
	return &SettingsService{store: st}
}

// GetSettings returns the persisted settings merged over the defaults.
func (s *SettingsService) GetSettings() Settings {
	def := DefaultSettings()
	st := s.store
	return Settings{
		ChatModelPath:      st.GetSetting("chat_model_path", def.ChatModelPath),
		EmbeddingModelPath: st.GetSetting("embedding_model_path", def.EmbeddingModelPath),
		ServerPort:         getInt(st, "server_port", def.ServerPort),
		MaxTokens:          getInt(st, "max_tokens", def.MaxTokens),
	}
}

// SaveSettings persists the given settings.
func (s *SettingsService) SaveSettings(settings Settings) error {
	st := s.store
	if err := st.SetSetting("chat_model_path", settings.ChatModelPath); err != nil {
		return err
	}
	if err := st.SetSetting("embedding_model_path", settings.EmbeddingModelPath); err != nil {
		return err
	}
	if err := st.SetSetting("server_port", strconv.Itoa(settings.ServerPort)); err != nil {
		return err
	}
	return st.SetSetting("max_tokens", strconv.Itoa(settings.MaxTokens))
}

func getInt(st *store.Store, key string, def int) int {
	v := st.GetSetting(key, "")
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
