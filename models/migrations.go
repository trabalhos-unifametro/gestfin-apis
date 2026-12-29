package models

import (
	"gestfin-apis/database"
	"gestfin-apis/utils"
)

func RunMigrations() {
	db := database.OpenConnection()
	if db == nil {
		utils.LogMessage{Title: "[MIGRATIONS] Database connection unavailable", Body: "OpenConnection returned nil"}.Error()
		return
	}
	if err := db.Exec("CREATE SCHEMA IF NOT EXISTS gestfin").Error; err != nil {
		utils.LogMessage{Title: "[MIGRATIONS] Error creating schema gestfin", Body: err.Error()}.Error()
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		utils.LogMessage{Title: "[MIGRATIONS] Error on db.AutoMigrate(User{})", Body: err.Error()}.Error()
	}
	if err := db.AutoMigrate(&Expenses{}); err != nil {
		utils.LogMessage{Title: "[MIGRATIONS] Error on db.AutoMigrate(Expenses{})", Body: err.Error()}.Error()
	}
	if err := db.AutoMigrate(&Goals{}); err != nil {
		utils.LogMessage{Title: "[MIGRATIONS] Error on db.AutoMigrate(Goals{})", Body: err.Error()}.Error()
	}
}
