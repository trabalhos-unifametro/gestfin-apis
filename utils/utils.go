package utils

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

var (
	SMTP     string
	FROM     string
	PORT     int
	USERNAME string
	PASSWORD string
	envOnce  sync.Once
)

func IsEmpty(value string) bool {
	return len(strings.TrimSpace(value)) == 0
}

func EncryptPassword(password string) string {
	passwordByte := []byte(password)
	hashedPassword, err := bcrypt.GenerateFromPassword(passwordByte, bcrypt.DefaultCost)
	if err != nil {
		LogMessage{Title: "[MAIN>UTILS] Error on EncryptPassword()", Body: err.Error()}.Error()
	}
	return string(hashedPassword)
}

func ComparePassword(password1, password2 string) error {
	return bcrypt.CompareHashAndPassword(
		[]byte(password1),
		[]byte(password2),
	)
}

func GenerateCode(length int) string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	code := make([]byte, length)
	for i := range code {
		code[i] = charset[rng.Intn(len(charset))]
	}

	return string(code)
}

func initEnv() {
	envOnce.Do(func() {
		// Carrega .env local se existir (variáveis já definidas no ambiente/container têm precedência).
		_ = godotenv.Load(".env")
		if strings.EqualFold(os.Getenv("APP_ENV"), "development") || strings.EqualFold(os.Getenv("ENV"), "development") {
			_ = godotenv.Load(".env.development")
		}
	})
}

func FirstEnv(defaultVal string, keys ...string) string {
	initEnv()
	for _, key := range keys {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" {
			return val
		}
	}
	return defaultVal
}

func LoadENVs() {
	initEnv()
	SMTP = FirstEnv("", "SMTP_HOST", "SMTP_EMAIL", "SMTP")
	FROM = FirstEnv("", "SMTP_FROM", "FROM_EMAIL", "FROM")
	USERNAME = FirstEnv("", "SMTP_USER", "USERNAME_EMAIL")
	PASSWORD = FirstEnv("", "SMTP_PASS", "PASSWORD_EMAIL")
	PORT, _ = strconv.Atoi(FirstEnv("587", "SMTP_PORT", "PORT_EMAIL", "PORT"))
}

func CheckToSend(emails string) string {
	env := FirstEnv("PRODUCTION", "APP_ENV", "ENV")
	if strings.EqualFold(env, "DEVELOPMENT") {
		if devEmail := FirstEnv("", "EMAIL_DEV"); devEmail != "" {
			return strings.ToLower(devEmail)
		}
	}
	return strings.ToLower(emails)
}

func GodotEnv(key string) string {
	initEnv()
	return os.Getenv(key)
}
