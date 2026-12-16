package configs

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
// Required values are validated at startup; missing required values cause a
// fatal error so the service never starts in an insecure or misconfigured state.
type Config struct {
	Port           string
	MongoURI       string
	DBName         string
	JWTSecret      []byte
	AllowedOrigins []string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	HeaderTimeout  time.Duration
	IdleTimeout    time.Duration
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("FATAL: JWT_SECRET environment variable is required and must not be empty")
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("FATAL: MONGO_URI environment variable is required and must not be empty")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbName := os.Getenv("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "razorblog"
	}

	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))

	readTimeout := mustDuration(os.Getenv("READ_TIMEOUT"), 10*time.Second)
	writeTimeout := mustDuration(os.Getenv("WRITE_TIMEOUT"), 10*time.Second)
	headerTimeout := mustDuration(os.Getenv("HEADER_TIMEOUT"), 10*time.Second)
	idleTimeout := mustDuration(os.Getenv("IDLE_TIMEOUT"), 120*time.Second)

	return &Config{
		Port:           port,
		MongoURI:       mongoURI,
		DBName:         dbName,
		JWTSecret:      jwtSecret,
		AllowedOrigins: allowedOrigins,
		ReadTimeout:    readTimeout,
		WriteTimeout:   writeTimeout,
		HeaderTimeout:  headerTimeout,
		IdleTimeout:    idleTimeout,
	}
}

// parseAllowedOrigins splits a comma-separated origins string into a trimmed
// slice, dropping empty entries. An empty input yields an empty slice (deny
// all cross-origin requests by default in production).
func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}

// mustDuration parses a duration string, falling back to a default when the
// value is missing or invalid. Invalid non-empty values are logged (not fatal)
// so a typo does not crash the service but is visible in logs.
func mustDuration(raw string, def time.Duration) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		log.Printf("WARNING: invalid duration %q, using default %v: %v", raw, def, err)
		return def
	}
	return d
}

// String returns a safe, secret-free representation of the config for logging.
func (c *Config) String() string {
	return safeConfig{
		Port:           c.Port,
		DBName:         c.DBName,
		AllowedOrigins: c.AllowedOrigins,
		ReadTimeout:    c.ReadTimeout,
		WriteTimeout:   c.WriteTimeout,
		HeaderTimeout:  c.HeaderTimeout,
		IdleTimeout:    c.IdleTimeout,
	}.String()
}

type safeConfig struct {
	Port           string
	DBName         string
	AllowedOrigins []string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	HeaderTimeout  time.Duration
	IdleTimeout    time.Duration
}

func (s safeConfig) String() string {
	return strings.Join([]string{
		"port=" + s.Port,
		"db=" + s.DBName,
		"origins=" + strings.Join(s.AllowedOrigins, ","),
		"read_timeout=" + s.ReadTimeout.String(),
		"write_timeout=" + s.WriteTimeout.String(),
		"header_timeout=" + s.HeaderTimeout.String(),
		"idle_timeout=" + s.IdleTimeout.String(),
	}, " ")
}
