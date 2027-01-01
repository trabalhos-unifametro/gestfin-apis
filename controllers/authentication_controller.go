package controllers

import (
	"encoding/json"
	"gestfin-apis/auth"
	"gestfin-apis/database"
	"gestfin-apis/emails"
	"gestfin-apis/models"
	"gestfin-apis/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func SignUp(c *fiber.Ctx) error {
	var payload struct {
		Name      string `json:"name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
		Gender    string `json:"gender"`
		DateBirth string `json:"date_birth"`
	}
	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
	}
	if utils.IsEmpty(payload.Email) || utils.IsEmpty(payload.Password) {
		return c.Status(fiber.StatusBadRequest).JSON("É obrigatório informar email e senha.")
	}
	if len(payload.Password) < 6 {
		return c.Status(fiber.StatusBadRequest).JSON("A senha precisa conter no mínimo 6 caracteres.")
	}

	existing := models.User{Email: strings.TrimSpace(payload.Email)}
	_ = existing.FindByEmail()
	if existing.ID > 0 {
		return c.Status(fiber.StatusConflict).JSON("Este e-mail já está cadastrado.")
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = strings.Split(strings.TrimSpace(payload.Email), "@")[0]
	}
	gender := ""
	switch strings.ToUpper(strings.TrimSpace(payload.Gender)) {
	case "M", "MASCULINO":
		gender = "M"
	case "F", "FEMININO":
		gender = "F"
	}

	var dob time.Time
	if strings.TrimSpace(payload.DateBirth) != "" {
		if parsed, err := time.Parse("02/01/2006", strings.TrimSpace(payload.DateBirth)); err == nil {
			dob = parsed
		}
	}

	hash := utils.EncryptPassword(payload.Password)
	user := models.User{
		Name:           name,
		Role:           "USER",
		Email:          strings.ToLower(strings.TrimSpace(payload.Email)),
		Gender:         gender,
		DateBirth:      dob,
		Password:       hash,
		PasswordDigest: hash,
	}

	db := database.OpenConnection()
	if err := db.Table("gestfin.users").Create(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao cadastrar usuário.")
	}

	jwtWrapper := auth.JwtWrapper{
		SecretKey:       utils.GodotEnv("JWT_SECRET_KEY"),
		Issuer:          "AuthService",
		ExpirationHours: 120,
	}
	generatedToken, _ := jwtWrapper.GenerateToken(int(user.ID))

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"token": generatedToken,
		"name":  user.Name,
	})
}

func SignIn(c *fiber.Ctx) error {
	body := c.Body()
	user := models.User{}

	if err := json.Unmarshal(body, &user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
	}

	if utils.IsEmpty(user.Email) || utils.IsEmpty(user.Password) {
		return c.Status(fiber.StatusBadRequest).JSON("É obrigatório informar email e senha.")
	}

	if err := user.FindByEmail(); err != nil || user.ID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Usuário não cadastrado na base.")
	}

	errPassword := utils.ComparePassword(user.PasswordDigest, user.Password)

	if errPassword == nil {
		jwtWrapper := auth.JwtWrapper{
			SecretKey:       utils.GodotEnv("JWT_SECRET_KEY"),
			Issuer:          "AuthService",
			ExpirationHours: 120,
		}

		generatedToken, _ := jwtWrapper.GenerateToken(int(user.ID))

		var response struct {
			Token string `json:"token"`
			Name  string `json:"name"`
		}

		response.Token = generatedToken
		response.Name = user.Name
		return c.Status(fiber.StatusOK).JSON(response)
	}

	return c.Status(fiber.StatusBadRequest).JSON("Senha incorreta.")
}

func GenerateCodeRecoverPassword(c *fiber.Ctx) error {
	body := c.Body()
	user := models.User{}

	if err := json.Unmarshal(body, &user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
	}

	if utils.IsEmpty(user.Email) {
		return c.Status(fiber.StatusBadRequest).JSON("É obrigatório informar o email.")
	}

	if err := user.FindByEmail(); err != nil || user.ID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Usuário não cadastrado na base.")
	}

	// GestFin utiliza código de 5 dígitos (compatível com varchar(5) e mockups)
	user.CodeRecovery = utils.GenerateCode(5)

	if user.SaveCodeRecover() {
		if err := emails.SendEmailCodeRandom(user); err == nil {
			return c.Status(fiber.StatusOK).JSON("O código foi enviado ao seu email!")
		}
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao tentar enviar código por e-mail.")
	}
	return c.Status(fiber.StatusBadRequest).JSON("Erro ao tentar gerar código.")
}

func ConfirmCode(c *fiber.Ctx) error {
	body := c.Body()
	user := models.User{}

	if err := json.Unmarshal(body, &user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
	}

	if utils.IsEmpty(user.Email) || utils.IsEmpty(user.CodeRecovery) {
		return c.Status(fiber.StatusBadRequest).JSON("É obrigatório informar o email e o código.")
	}
	confirm := user.ConfirmCodeRecover()
	if confirm {
		return c.Status(fiber.StatusOK).JSON("Código validado com sucesso!")
	}
	return c.Status(fiber.StatusBadRequest).JSON("Código inválido ou expirado.")
}

func RecoverPassword(c *fiber.Ctx) error {
	body := c.Body()
	dataUser := models.DataUser{}
	user := models.User{}

	if err := json.Unmarshal(body, &dataUser); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
	}
	user.Email = dataUser.Email
	user.CodeRecovery = dataUser.CodeRecovery

	if isValid, message := dataUser.ValidationRecoverPassword(); !isValid {
		return c.Status(fiber.StatusBadRequest).JSON(message)
	}

	if err := user.FindByEmailAndCodeRecovery(); err != nil || user.ID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON("Código inválido ou expirado.")
	}

	user.PasswordDigest = utils.EncryptPassword(dataUser.NewPassword)
	if user.ResetPassword() {
		_ = emails.SuccessfulRecoverPassword(user)
		return c.Status(fiber.StatusOK).JSON("Nova senha atualizada com sucesso!")
	}
	return c.Status(fiber.StatusBadRequest).JSON("Erro ao tentar atualizar nova senha.")
}

func UpdateDataUser(c *fiber.Ctx) error {
	if session, err := ValidateTokenSession(c); err == nil {
		body := c.Body()
		user := models.User{}

		if err := json.Unmarshal(body, &user); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
		}

		if user.ID == 0 {
			user.ID = uint(session.UserID)
		}
		if uint(session.UserID) != user.ID {
			return c.Status(fiber.StatusBadRequest).JSON("Identificador do usuário está incorreto!")
		}

		if exists := user.FindUserByEmailAndNotID(); exists {
			return c.Status(fiber.StatusBadRequest).JSON("Email já está em uso, escolha outro.")
		}

		if utils.IsEmpty(user.Email) || utils.IsEmpty(user.Cellphone) {
			return c.Status(fiber.StatusBadRequest).JSON("É obrigatório informar email e telefone.")
		}

		if err = user.Update(); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Ocorreu um erro ao atualizar os dados do usuário.")
		}

		return c.Status(fiber.StatusOK).JSON("Dados atualizados com sucesso!")
	}
	return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
}

func ChangePassword(c *fiber.Ctx) error {
	if session, err := ValidateTokenSession(c); err == nil {
		body := c.Body()
		dataUser := models.DataUser{}
		user := models.User{}

		if err := json.Unmarshal(body, &dataUser); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON("Estrutura de dados incorreta!")
		}

		if dataUser.ID == 0 {
			dataUser.ID = uint(session.UserID)
		}
		if uint(session.UserID) != dataUser.ID {
			return c.Status(fiber.StatusBadRequest).JSON("Usuário ID incorreto!")
		}

		user.ID = dataUser.ID

		if exists := user.FindUserByID(); !exists {
			return c.Status(fiber.StatusBadRequest).JSON("Usuário não foi encontrado.")
		}

		if isValid, message := dataUser.ValidationChangePassword(); !isValid {
			return c.Status(fiber.StatusBadRequest).JSON(message)
		}

		user.PasswordDigest = utils.EncryptPassword(dataUser.NewPassword)

		if success := user.UpdatePassword(); success {
			return c.Status(fiber.StatusOK).JSON("Nova senha salva com sucesso!")
		}
		return c.Status(fiber.StatusBadRequest).JSON("Erro ao tentar atualizar senha.")
	}
	return c.Status(fiber.StatusUnauthorized).JSON("Você não tem acesso a essa rota.")
}
