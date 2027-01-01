package controllers

import (
	"encoding/json"
	"gestfin-apis/models"
	"strings"

	"github.com/gofiber/fiber/v2"
)

var allowedUserColumns = map[string]string{
	"NAME":       "name",
	"EMAIL":      "email",
	"DATE_BIRTH": "date_birth",
	"TEL":        "telephone",
	"TELEPHONE":  "telephone",
	"CELL":       "cellphone",
	"CELLPHONE":  "cellphone",
	"GENDER":     "gender",
	"SALARY":     "salary",
}

func GetUserDataByToken(c *fiber.Ctx) error {
	if session, err := ValidateTokenSession(c); err == nil {
		var user = models.User{ID: uint(session.UserID)}
		var dataUser models.DataUser

		if err, dataUser = user.FindByID(); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Usuário não encontrado!")
		}

		return c.Status(fiber.StatusOK).JSON(dataUser)
	} else {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem autorização!")
	}
}

func UpdateUserByColumn(c *fiber.Ctx) error {
	if session, err := ValidateTokenSession(c); err == nil {
		body := c.Body()
		u := models.User{ID: uint(session.UserID)}
		var payload struct {
			NewValue string `json:"new_value"`
			Column   string `json:"column"`
		}

		if err := json.Unmarshal(body, &payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
		}

		dbColumn, ok := allowedUserColumns[strings.ToUpper(strings.TrimSpace(payload.Column))]
		if !ok {
			return c.Status(fiber.StatusBadRequest).JSON("Informe um campo válido para edição.")
		}

		if err = u.UpdateByColumn(dbColumn, payload.NewValue); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Ocorreu um erro ao tentar atualizar o campo.")
		}

		return c.Status(fiber.StatusOK).JSON("Dados atualizados com sucesso!")
	} else {
		return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota ")
	}
}
