package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/sha3"
)

type Manager struct {
	configPath string
	key        []byte
	config     map[string]interface{}
}

type Config struct {
	Servers         []ServerConfig `json:"servers"`
	Profiles        []Profile      `json:"profiles"`
	Settings        Settings       `json:"settings"`
	LastConnected   string         `json:"lastConnected"`
	AutoConnect     bool           `json:"autoConnect"`
	KillSwitch      bool           `json:"killSwitch"`
	AutoReconnect   bool           `json:"autoReconnect"`
	SplitTunneling  bool           `json:"splitTunneling"`
}

type ServerConfig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	Config      string `json:"config,omitempty"`
	Country     string `json:"country"`
	City        string `json:"city"`
	Ping        int    `json:"ping"`
	Load        int    `json:"load"`
}

type Profile struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Servers     []string       `json:"servers"`
	Settings    ProfileSettings `json:"settings"`
}

type ProfileSettings struct {
	Protocol    string `json:"protocol"`
	Security    string `json:"security"`
	Obfuscation string `json:"obfuscation"`
}

type Settings struct {
	Theme              string `json:"theme"`
	Language           string `json:"language"`
	StartMinimized     bool   `json:"startMinimized"`
	ShowNotifications  bool   `json:"showNotifications"`
	AutoUpdate         bool   `json:"autoUpdate"`
	LogLevel           string `json:"logLevel"`
	DNS                DNSSettings `json:"dns"`
	Security           SecuritySettings `json:"security"`
}

type DNSSettings struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
	DoH       bool   `json:"doh"`
	DoT       bool   `json:"dot"`
	Custom    []string `json:"custom"`
}

type SecuritySettings struct {
	ZeroLogs          bool `json:"zeroLogs"`
	TrafficObfuscation bool `json:"trafficObfuscation"`
	AntiDPI           bool `json:"antiDpi"`
	IPv6LeakProtection bool `json:"ipv6LeakProtection"`
	WebRTCLeakProtection bool `json:"webrtcLeakProtection"`
}

func NewManager() *Manager {
	configDir := getConfigDir()
	configPath := filepath.Join(configDir, "config.enc")

	// Generate or load encryption key
	key := generateKey()

	return &Manager{
		configPath: configPath,
		key:        key,
		config:     make(map[string]interface{}),
	}
}

func getConfigDir() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".v2raysignted")
}

func generateKey() []byte {
	// In a real application, this should be derived from user password
	// For now, we'll use a fixed salt for simplicity
	salt := []byte("v2raysignted-salt-2026")
	password := []byte("default-password-change-this")

	return pbkdf2.Key(password, salt, 100000, 32, sha3.New256)
}

func (m *Manager) Load() error {
	// Ensure config directory exists
	configDir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Check if config file exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// Create default config
		return m.createDefaultConfig()
	}

	// Read and decrypt config
	encryptedData, err := ioutil.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	decryptedData, err := m.decrypt(encryptedData)
	if err != nil {
		return fmt.Errorf("failed to decrypt config: %w", err)
	}

	if err := json.Unmarshal(decryptedData, &m.config); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	return nil
}

func (m *Manager) Save() error {
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	encryptedData, err := m.encrypt(data)
	if err != nil {
		return fmt.Errorf("failed to encrypt config: %w", err)
	}

	if err := ioutil.WriteFile(m.configPath, encryptedData, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (m *Manager) createDefaultConfig() error {
	defaultConfig := Config{
		Servers: []ServerConfig{
			{
				ID:       "default-us",
				Name:     "US West (Default)",
				Host:     "us-west.v2ray.example.com",
				Port:     443,
				Protocol: "v2ray",
				Country:  "US",
				City:     "Los Angeles",
				Ping:     45,
				Load:     30,
			},
		},
		Profiles: []Profile{
			{
				ID:          "default",
				Name:        "Default Profile",
				Description: "Default VPN profile",
				Servers:     []string{"default-us"},
				Settings: ProfileSettings{
					Protocol:    "v2ray",
					Security:    "auto",
					Obfuscation: "none",
				},
			},
		},
		Settings: Settings{
			Theme:             "dark",
			Language:          "en",
			StartMinimized:    false,
			ShowNotifications: true,
			AutoUpdate:        true,
			LogLevel:          "info",
			DNS: DNSSettings{
				Primary:   "8.8.8.8",
				Secondary: "1.1.1.1",
				DoH:       false,
				DoT:       false,
			},
			Security: SecuritySettings{
				ZeroLogs:             false,
				TrafficObfuscation:   true,
				AntiDPI:              true,
				IPv6LeakProtection:   true,
				WebRTCLeakProtection: true,
			},
		},
		LastConnected:  "",
		AutoConnect:    false,
		KillSwitch:     true,
		AutoReconnect:  true,
		SplitTunneling: false,
	}

	configData, err := json.Marshal(defaultConfig)
	if err != nil {
		return err
	}

	m.config = make(map[string]interface{})
	if err := json.Unmarshal(configData, &m.config); err != nil {
		return err
	}

	return m.Save()
}

func (m *Manager) GetConfig() map[string]interface{} {
	return m.config
}

func (m *Manager) SaveConfig(config map[string]interface{}) error {
	m.config = config
	return m.Save()
}

func (m *Manager) GetServers() ([]ServerConfig, error) {
	serversData, ok := m.config["servers"]
	if !ok {
		return nil, fmt.Errorf("servers not found in config")
	}

	serversJSON, err := json.Marshal(serversData)
	if err != nil {
		return nil, err
	}

	var servers []ServerConfig
	if err := json.Unmarshal(serversJSON, &servers); err != nil {
		return nil, err
	}

	return servers, nil
}

func (m *Manager) GetSettings() (Settings, error) {
	settingsData, ok := m.config["settings"]
	if !ok {
		return Settings{}, fmt.Errorf("settings not found in config")
	}

	settingsJSON, err := json.Marshal(settingsData)
	if err != nil {
		return Settings{}, err
	}

	var settings Settings
	if err := json.Unmarshal(settingsJSON, &settings); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func (m *Manager) UpdateServer(serverID string, server ServerConfig) error {
	servers, err := m.GetServers()
	if err != nil {
		return err
	}

	for i, s := range servers {
		if s.ID == serverID {
			servers[i] = server
			break
		}
	}

	m.config["servers"] = servers
	return m.Save()
}

func (m *Manager) encrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

func (m *Manager) decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}