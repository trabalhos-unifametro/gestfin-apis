package models

import (
	"gestfin-apis/database"
	"gestfin-apis/utils"
	"time"
)

// RunSeed cria o usuário demo e registros iniciais de forma 100% idempotente.
func RunSeed() {
	db := database.OpenConnection()
	if db == nil {
		utils.LogMessage{Title: "[SEED] Database connection unavailable", Body: "OpenConnection returned nil"}.Error()
		return
	}

	demoEmail := utils.FirstEnv("demo@gestfin.rafaelleonan.com.br", "DEMO_USER_EMAIL")
	demoPassword := utils.FirstEnv("Gestfin@123", "DEMO_USER_PASSWORD")
	demoName := utils.FirstEnv("Usuário Demo", "DEMO_USER_NAME")

	var userCount int64
	if err := db.Table("gestfin.users").Where("email ILIKE ?", demoEmail).Count(&userCount).Error; err != nil || userCount > 0 {
		return
	}

	hash := utils.EncryptPassword(demoPassword)
	demoUser := User{
		Name:           demoName,
		Role:           "USER",
		Email:          demoEmail,
		Gender:         "M",
		Cellphone:      "(85) 9 9999-0000",
		Telephone:      "(85) 3333-0000",
		DateBirth:      time.Date(1998, 5, 15, 0, 0, 0, 0, time.UTC),
		Password:       hash,
		PasswordDigest: hash,
		Salary:         4500.00,
	}
	if err := db.Table("gestfin.users").Create(&demoUser).Error; err != nil {
		utils.LogMessage{Title: "[SEED] Error creating demo user", Body: err.Error()}.Error()
		return
	}

	monthYear := time.Now().Format("01/06")
	initialExpenses := []Expenses{
		{Name: "Aluguel", Value: 1200.00, MonthYear: monthYear, UserID: int(demoUser.ID)},
		{Name: "Energia elétrica", Value: 210.50, MonthYear: monthYear, UserID: int(demoUser.ID)},
		{Name: "Internet e telefone", Value: 129.90, MonthYear: monthYear, UserID: int(demoUser.ID)},
		{Name: "Supermercado", Value: 750.00, MonthYear: monthYear, UserID: int(demoUser.ID)},
	}
	for i := range initialExpenses {
		_ = db.Table("gestfin.expenses").Create(&initialExpenses[i]).Error
	}

	initialGoals := []Goals{
		{Name: "Reserva de emergência", Value: 12000.00, SavedValue: 4500.00, DeadlineDate: "31/12/2027", Completed: false, UserID: int(demoUser.ID)},
		{Name: "Viagem de férias", Value: 3500.00, SavedValue: 1400.00, DeadlineDate: "15/07/2027", Completed: false, UserID: int(demoUser.ID)},
	}
	for i := range initialGoals {
		_ = db.Table("gestfin.goals").Create(&initialGoals[i]).Error
	}
}
