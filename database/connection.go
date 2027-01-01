package database

import (
	"gestfin-apis/utils"
	"net/url"
	"strings"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	sharedDB *gorm.DB
	dbMu     sync.Mutex
)

func normalizePostgresDSN(raw string) string {
	dsn := strings.TrimSpace(raw)
	if dsn == "" {
		return dsn
	}

	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := url.Parse(dsn)
		if err != nil {
			return dsn
		}
		q := parsed.Query()
		host := strings.ToLower(parsed.Hostname())
		isLocal := host == "localhost" || host == "127.0.0.1" || host == "postgres" || host == "db"
		if q.Get("sslmode") == "" && !isLocal {
			q.Set("sslmode", "require")
		}
		parsed.RawQuery = q.Encode()
		return parsed.String()
	}

	return dsn
}

func OpenConnection() *gorm.DB {
	dbMu.Lock()
	defer dbMu.Unlock()

	if sharedDB != nil {
		return sharedDB
	}

	dsn := normalizePostgresDSN(utils.FirstEnv("", "DATABASE_URL", "CONNECTION_DB"))
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: "gestfin.",
		},
	})
	if err != nil {
		utils.LogMessage{Title: "[DATABASE>CONNECTION] Error on OpenConnection()", Body: err.Error()}.Error()
		return nil
	}

	// Pool conservador para Neon Serverless (scale-to-zero) e Render Free
	sqlDB, err := database.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(5)
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetConnMaxIdleTime(2 * time.Minute)
		sqlDB.SetConnMaxLifetime(15 * time.Minute)
	}

	_ = database.Exec("CREATE SCHEMA IF NOT EXISTS gestfin").Error
	_ = database.Exec("SET search_path TO gestfin, public").Error

	sharedDB = database
	return sharedDB
}

// CloseConnection mantém o pool compartilhado ativo para reutilização entre requisições.
func CloseConnection(_ *gorm.DB) error {
	return nil
}
