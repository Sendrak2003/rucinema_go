package redis

import (
	"context"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
		},
		{
			name: "valid config",
			config: &Config{
				Host:         "localhost",
				Port:         6379,
				Password:     "",
				DB:           0,
				PoolSize:     10,
				MinIdleConns: 2,
				PoolTimeout:  4 * time.Second,
				IdleTimeout:  5 * time.Minute,
				MaxRetries:   3,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client != nil {
				defer client.Close()
				
				// Test connection
				ctx := context.Background()
				if err := client.Ping(ctx); err != nil {
					t.Errorf("Ping() failed: %v", err)
				}
			}
		})
	}
}

func TestClient_Health(t *testing.T) {
	config := &Config{
		Host:         "localhost",
		Port:         6379,
		Password:     "",
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 2,
		PoolTimeout:  4 * time.Second,
		IdleTimeout:  5 * time.Minute,
		MaxRetries:   3,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
		return
	}
	defer client.Close()

	ctx := context.Background()
	healthy, err := client.Health(ctx)
	if err != nil {
		t.Errorf("Health() error = %v", err)
	}
	if !healthy {
		t.Error("Health() returned false, expected true")
	}
}

func TestClient_Stats(t *testing.T) {
	config := &Config{
		Host:         "localhost",
		Port:         6379,
		Password:     "",
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 2,
		PoolTimeout:  4 * time.Second,
		IdleTimeout:  5 * time.Minute,
		MaxRetries:   3,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
		return
	}
	defer client.Close()

	stats := client.Stats()
	if stats == nil {
		t.Error("Stats() returned nil")
	}
}
