package emails

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"gestfin-apis/utils"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-gomail/gomail"
)

const defaultResendFrom = "GestFin <noreply-gestfin@rafaelleonan.com.br>"

func MountEmail(body, title, email string) error {
	recipient := utils.CheckToSend(email)
	resendKey := utils.FirstEnv("", "RESEND_API_KEY")

	if resendKey != "" {
		return sendViaResend(resendKey, recipient, title, body)
	}

	if strings.TrimSpace(utils.SMTP) != "" {
		return sendViaSMTP(recipient, title, body)
	}

	return errors.New("nenhum provedor de e-mail configurado (defina RESEND_API_KEY ou SMTP_HOST)")
}

func sendViaResend(apiKey, to, subject, htmlBody string) error {
	from := utils.FirstEnv(defaultResendFrom, "RESEND_FROM", "SMTP_FROM", "FROM_EMAIL")
	payload := map[string]interface{}{
		"from":    from,
		"to":      []string{to},
		"subject": subject,
		"html":    htmlBody,
	}

	rawBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(rawBody))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		utils.LogMessage{Title: "[EMAILS>RESEND] HTTP request failed", Body: err.Error()}.Error()
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		errMsg := fmt.Sprintf("resend returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
		utils.LogMessage{Title: "[EMAILS>RESEND] API error", Body: errMsg}.Error()
		return errors.New(errMsg)
	}

	return nil
}

func sendViaSMTP(to, subject, htmlBody string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", utils.FirstEnv(defaultResendFrom, "SMTP_FROM", "FROM_EMAIL", "FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(utils.SMTP, utils.PORT, utils.USERNAME, utils.PASSWORD)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	return d.DialAndSend(m)
}
