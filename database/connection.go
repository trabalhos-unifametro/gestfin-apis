package database

import (
	"gestfin-apis/utils"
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

func OpenConnection() *gorm.DB {
	dbMu.Lock()
	defer dbMu.Unlock()

	if sharedDB != nil {
		return sharedDB
	}

	dsn := utils.FirstEnv("", "DATABASE_URL", "CONNECTION_DB")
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

	sqlDB, err := database.DB()
	if err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	sharedDB = database
	return sharedDB
}

// CloseConnection mantém o pool compartilhado ativo para reutilização entre requisições.
func CloseConnection(_ *gorm.DB) error {
	return nil
}
