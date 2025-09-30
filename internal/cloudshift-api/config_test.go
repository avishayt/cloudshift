package api

import (
	"os"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadConfig(t *testing.T) {
	// Reset viper state
	viper.Reset()

	tests := []struct {
		name     string
		envVars  map[string]string
		expected Config
	}{
		{
			name:    "default values",
			envVars: map[string]string{},
			expected: Config{
				Server: ServerConfig{
					Host: "0.0.0.0",
					Port: 8080,
				},
				Database: DatabaseConfig{
					Host:     "postgresql",
					Port:     5432,
					User:     "postgres",
					Password: "changeme",
					DBName:   "cloudshift",
					SSLMode:  "disable",
				},
				Logging: LoggingConfig{
					Level: "info",
				},
			},
		},
		{
			name: "environment variables",
			envVars: map[string]string{
				"SERVER_HOST":    "127.0.0.1",
				"SERVER_PORT":    "9090",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5433",
				"DB_USER":        "testuser",
				"DB_PASSWORD":    "testpass",
				"DB_NAME":        "testdb",
				"DB_SSLMODE":     "require",
				"LOG_LEVEL":      "debug",
			},
			expected: Config{
				Server: ServerConfig{
					Host: "127.0.0.1",
					Port: 9090,
				},
				Database: DatabaseConfig{
					Host:     "localhost",
					Port:     5433,
					User:     "testuser",
					Password: "testpass",
					DBName:   "testdb",
					SSLMode:  "require",
				},
				Logging: LoggingConfig{
					Level: "debug",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset viper for each test
			viper.Reset()

			// Set environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
				defer os.Unsetenv(key)
			}

			config, err := LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig() error = %v", err)
			}

			if config.Server.Host != tt.expected.Server.Host {
				t.Errorf("Server.Host = %v, want %v", config.Server.Host, tt.expected.Server.Host)
			}
			if config.Server.Port != tt.expected.Server.Port {
				t.Errorf("Server.Port = %v, want %v", config.Server.Port, tt.expected.Server.Port)
			}
			if config.Database.Host != tt.expected.Database.Host {
				t.Errorf("Database.Host = %v, want %v", config.Database.Host, tt.expected.Database.Host)
			}
			if config.Logging.Level != tt.expected.Logging.Level {
				t.Errorf("Logging.Level = %v, want %v", config.Logging.Level, tt.expected.Logging.Level)
			}
		})
	}
}

func TestDatabaseConfig_DSN(t *testing.T) {
	config := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "testuser",
		Password: "testpass",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	actual := config.DSN()

	if actual != expected {
		t.Errorf("DSN() = %v, want %v", actual, expected)
	}
}