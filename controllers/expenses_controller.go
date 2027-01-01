package controllers

import (
	"encoding/json"
	"gestfin-apis/database"
	"gestfin-apis/models"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func ListExpenses(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	db := database.OpenConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON("Erro ao conectar ao banco de dados.")
	}

	search := strings.TrimSpace(c.Query("search"))
	query := db.Table("gestfin.expenses").Where("user_id = ? AND deleted_at IS NULL", session.UserID)
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	var expenses []models.Expenses
	if err := query.Order("id DESC").Find(&expenses).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao listar despesas.")
	}

	var user models.User
	_ = db.Table("gestfin.users").Select("salary").Where("id = ?", session.UserID).First(&user).Error

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"salary":   user.Salary,
		"expenses": expenses,
	})
}

func CreateExpense(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	var payload struct {
		Name      string  `json:"name"`
		Value     float64 `json:"value"`
		MonthYear string  `json:"month_year"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta.")
	}
	if strings.TrimSpace(payload.Name) == "" || payload.Value < 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Informe o nome e um valor válido para a despesa.")
	}
	if strings.TrimSpace(payload.MonthYear) == "" {
		payload.MonthYear = time.Now().Format("01/06")
	}

	expense := models.Expenses{
		Name:      strings.TrimSpace(payload.Name),
		Value:     payload.Value,
		MonthYear: payload.MonthYear,
		UserID:    session.UserID,
	}

	db := database.OpenConnection()
	if err := db.Table("gestfin.expenses").Create(&expense).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao salvar despesa.")
	}

	return c.Status(fiber.StatusCreated).JSON(expense)
}

func UpdateExpense(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON("ID da despesa inválido.")
	}

	var payload struct {
		Name      string  `json:"name"`
		Value     float64 `json:"value"`
		MonthYear string  `json:"month_year"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta.")
	}
	if strings.TrimSpace(payload.Name) == "" || payload.Value < 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Informe o nome e um valor válido.")
	}

	db := database.OpenConnection()
	updates := map[string]interface{}{
		"name":       strings.TrimSpace(payload.Name),
		"value":      payload.Value,
		"updated_at": time.Now().UTC(),
	}
	if strings.TrimSpace(payload.MonthYear) != "" {
		updates["month_year"] = strings.TrimSpace(payload.MonthYear)
	}

	res := db.Table("gestfin.expenses").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, session.UserID).
		Updates(updates)
	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON("Despesa não encontrada.")
	}

	var updated models.Expenses
	_ = db.Table("gestfin.expenses").Where("id = ?", id).First(&updated).Error
	return c.Status(fiber.StatusOK).JSON(updated)
}

func DeleteExpense(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON("ID da despesa inválido.")
	}

	db := database.OpenConnection()
	res := db.Table("gestfin.expenses").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, session.UserID).
		Update("deleted_at", time.Now().UTC())
	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON("Despesa não encontrada.")
	}

	return c.Status(fiber.StatusOK).JSON("Despesa excluída com sucesso!")
}

func SaveSalary(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	var payload struct {
		Salary float64 `json:"salary"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil || payload.Salary < 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Informe um valor de renda válido.")
	}

	db := database.OpenConnection()
	if err := db.Table("gestfin.users").
		Where("id = ?", session.UserID).
		Updates(map[string]interface{}{"salary": payload.Salary, "updated_at": time.Now().UTC()}).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao atualizar valor disponível.")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"salary": payload.Salary, "message": "Dados financeiros salvos com sucesso!"})
}
