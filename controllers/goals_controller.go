package controllers

import (
	"encoding/json"
	"gestfin-apis/database"
	"gestfin-apis/models"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func ListGoals(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	db := database.OpenConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON("Erro ao conectar ao banco de dados.")
	}

	search := strings.TrimSpace(c.Query("search"))
	query := db.Table("gestfin.goals").Where("user_id = ? AND deleted_at IS NULL", session.UserID)
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	var goals []models.Goals
	if err := query.Order("completed ASC, id DESC").Find(&goals).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao listar objetivos.")
	}

	return c.Status(fiber.StatusOK).JSON(goals)
}

func CreateGoal(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	var payload struct {
		Name         string  `json:"name"`
		Value        float64 `json:"value"`
		SavedValue   float64 `json:"saved_value"`
		DeadlineDate string  `json:"deadline_date"`
		Completed    bool    `json:"completed"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta.")
	}
	if strings.TrimSpace(payload.Name) == "" || payload.Value <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Informe o nome e o valor estimado do objetivo.")
	}

	goal := models.Goals{
		Name:         strings.TrimSpace(payload.Name),
		Value:        payload.Value,
		SavedValue:   payload.SavedValue,
		DeadlineDate: strings.TrimSpace(payload.DeadlineDate),
		Completed:    payload.Completed,
		UserID:       session.UserID,
	}

	db := database.OpenConnection()
	if err := db.Table("gestfin.goals").Create(&goal).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao criar objetivo.")
	}

	return c.Status(fiber.StatusCreated).JSON(goal)
}

func UpdateGoal(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON("ID do objetivo inválido.")
	}

	var payload struct {
		Name         *string  `json:"name"`
		Value        *float64 `json:"value"`
		SavedValue   *float64 `json:"saved_value"`
		DeadlineDate *string  `json:"deadline_date"`
		Completed    *bool    `json:"completed"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta.")
	}

	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}
	if payload.Name != nil && strings.TrimSpace(*payload.Name) != "" {
		updates["name"] = strings.TrimSpace(*payload.Name)
	}
	if payload.Value != nil && *payload.Value >= 0 {
		updates["value"] = *payload.Value
	}
	if payload.SavedValue != nil && *payload.SavedValue >= 0 {
		updates["saved_value"] = *payload.SavedValue
	}
	if payload.DeadlineDate != nil {
		updates["deadline_date"] = strings.TrimSpace(*payload.DeadlineDate)
	}
	if payload.Completed != nil {
		updates["completed"] = *payload.Completed
	}

	db := database.OpenConnection()
	res := db.Table("gestfin.goals").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, session.UserID).
		Updates(updates)
	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON("Objetivo não encontrado.")
	}

	var updated models.Goals
	_ = db.Table("gestfin.goals").Where("id = ?", id).First(&updated).Error
	return c.Status(fiber.StatusOK).JSON(updated)
}

func DeleteGoal(c *fiber.Ctx) error {
	session, err := ValidateTokenSession(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
	}

	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON("ID do objetivo inválido.")
	}

	db := database.OpenConnection()
	res := db.Table("gestfin.goals").
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, session.UserID).
		Update("deleted_at", time.Now().UTC())
	if res.Error != nil || res.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON("Objetivo não encontrado.")
	}

	return c.Status(fiber.StatusOK).JSON("Objetivo excluído com sucesso!")
}
