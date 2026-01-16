package abstraction

import (
	"testing"
)

func TestEngineFactory_NewEngine(t *testing.T) {
	factory := &EngineFactory{}

	tests := []struct {
		name        string
		engineType  EngineType
		expectError bool
	}{
		{"V2Ray", V2Ray, false},
		{"XRay", XRay, false},
		{"Trojan", Trojan, false},
		{"Shadowsocks", Shadowsocks, false},
		{"WireGuard", WireGuard, false},
		{"Unknown", EngineType("unknown"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine, err := factory.NewEngine(tt.engineType)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for engine type %s, but got none", tt.engineType)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for engine type %s: %v", tt.engineType, err)
				}
				if engine == nil {
					t.Errorf("Expected engine instance for type %s, but got nil", tt.engineType)
				}
			}
		})
	}
}

func TestV2RayEngine_ValidateConfig(t *testing.T) {
	engine := &V2RayEngine{}

	tests := []struct {
		name        string
		config      EngineConfig
		expectError bool
	}{
		{
			"Valid config",
			EngineConfig{Server: "example.com", Port: 443},
			false,
		},
		{
			"Missing server",
			EngineConfig{Port: 443},
			true,
		},
		{
			"Missing port",
			EngineConfig{Server: "example.com"},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.ValidateConfig(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for config %+v, but got none", tt.config)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for config %+v: %v", tt.config, err)
				}
			}
		})
	}
}

func TestParseConfig(t *testing.T) {
	jsonConfig := `{
		"type": "v2ray",
		"server": "example.com",
		"port": 443,
		"protocol": "vmess"
	}`

	config, err := ParseConfig(jsonConfig)
	if err != nil {
		t.Fatalf("Failed to parse config: %v", err)
	}

	if config.Type != V2Ray {
		t.Errorf("Expected type V2Ray, got %s", config.Type)
	}

	if config.Server != "example.com" {
		t.Errorf("Expected server example.com, got %s", config.Server)
	}

	if config.Port != 443 {
		t.Errorf("Expected port 443, got %d", config.Port)
	}
}