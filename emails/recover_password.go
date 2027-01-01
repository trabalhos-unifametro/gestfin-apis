package emails

import (
	"fmt"
	"gestfin-apis/models"
	"gestfin-apis/utils"
	"html"
	"strconv"
	"strings"
	"time"
)

const (
	gestfinBrandName    = "GestFin — Educação Financeira"
	gestfinSiteURL      = "https://gestfin.rafaelleonan.com.br"
	gestfinDefaultLogo  = "https://gestfin.rafaelleonan.com.br/logo-email.png"
	gestfinSupportEmail = "suporte-gestfin@rafaelleonan.com.br"
	gestfinCodeExpiry   = "24 horas"
)

type gestfinEmailConfig struct {
	LogoURL      string
	SiteURL      string
	SupportEmail string
	Year         string
}

func loadGestfinEmailConfig() gestfinEmailConfig {
	return gestfinEmailConfig{
		LogoURL:      utils.FirstEnv(gestfinDefaultLogo, "EMAIL_LOGO_URL"),
		SiteURL:      utils.FirstEnv(gestfinSiteURL, "APP_BASE_URL"),
		SupportEmail: utils.FirstEnv(gestfinSupportEmail, "SUPPORT_EMAIL"),
		Year:         strconv.Itoa(time.Now().UTC().Year()),
	}
}

func sanitizeDisplayName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "Usuário"
	}
	return html.EscapeString(trimmed)
}

func RenderRecoverCodeEmail(user models.User) string {
	cfg := loadGestfinEmailConfig()
	runes := []rune(strings.TrimSpace(user.CodeRecovery))
	chars := make([]string, 5)
	for i := 0; i < 5; i++ {
		if i < len(runes) {
			chars[i] = html.EscapeString(string(runes[i]))
		} else {
			chars[i] = "-"
		}
	}

	safeName := sanitizeDisplayName(user.Name)
	safeExpiry := html.EscapeString(gestfinCodeExpiry)
	safeSupport := html.EscapeString(cfg.SupportEmail)

	body := fmt.Sprintf(`
		<p style="margin: 0 0 12px; font-size: 18px; line-height: 1.5; color: #0B0B09;">Olá, <b>%s</b>!</p>
		<p style="margin: 0 0 24px; font-size: 15px; line-height: 1.6; color: #374151;">
			Recebemos uma solicitação para redefinir a senha da sua conta na <b>GestFin</b>.
			Abaixo está o seu código de verificação de <b>5 dígitos</b>:
		</p>
		<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin: 0 auto 22px; max-width: 380px; background-color: #0B0B09; border: 2px solid #DFAF67; border-radius: 8px;">
			<tr>
				<td align="center" style="padding: 16px 12px;">
					<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center">
						<tr align="center" valign="middle" style="font-family: 'Poppins', 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; color: #DFAF67; font-size: 28px; font-weight: 700; letter-spacing: 3px;">
							<td style="padding: 4px 10px;">%s</td>
							<td style="padding: 4px 10px;">%s</td>
							<td style="padding: 4px 10px;">%s</td>
							<td style="padding: 4px 10px;">%s</td>
							<td style="padding: 4px 10px;">%s</td>
						</tr>
					</table>
				</td>
			</tr>
		</table>
		<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin: 0 0 18px; background-color: #FDF8EE; border-left: 4px solid #DFAF67; border-radius: 6px;">
			<tr>
				<td style="padding: 12px 16px; font-size: 14px; line-height: 1.6; color: #3F2E10;">
					<b>Importante:</b> este código expira após <b>%s</b>. Após esse período, será necessário solicitar um novo código.
				</td>
			</tr>
		</table>
		<p style="margin: 0 0 14px; font-size: 13px; line-height: 1.6; color: #4B5563;">
			Caso você não tenha feito essa solicitação, ignore este e-mail ou entre em contato pelo suporte <b>%s</b>.<br/>
			A GestFin nunca solicita sua senha por e-mail. Não responda a esta mensagem.
		</p>
		<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color: #F4F4F4; border: 1px solid #E5E7EB; border-radius: 6px;">
			<tr>
				<td style="padding: 12px 16px; font-size: 13px; line-height: 1.6; font-weight: 700; color: #0B0B09;">
					Não compartilhe este código com ninguém.<br/>
					Nunca compartilhe sua senha com outra pessoa.
				</td>
			</tr>
		</table>`,
		safeName,
		chars[0], chars[1], chars[2], chars[3], chars[4],
		safeExpiry,
		safeSupport,
	)

	return MountLayoutTemplateEmail("Código para recuperação de senha", body, cfg)
}

func RenderRecoverSuccessEmail(user models.User) string {
	cfg := loadGestfinEmailConfig()
	safeName := sanitizeDisplayName(user.Name)
	safeSupport := html.EscapeString(cfg.SupportEmail)
	safeSite := html.EscapeString(cfg.SiteURL)

	body := fmt.Sprintf(`
		<p style="margin: 0 0 12px; font-size: 18px; line-height: 1.5; color: #0B0B09;">Olá, <b>%s</b>!</p>
		<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="margin: 0 0 20px; background-color: #FDF8EE; border-left: 4px solid #DFAF67; border-radius: 6px;">
			<tr>
				<td style="padding: 14px 16px; font-size: 16px; line-height: 1.5; font-weight: 700; color: #0B0B09;">
					Sua senha foi redefinida com sucesso!
				</td>
			</tr>
		</table>
		<p style="margin: 0 0 22px; font-size: 15px; line-height: 1.6; color: #374151;">
			Você já pode acessar normalmente sua conta na <b>GestFin</b> utilizando sua nova senha.
		</p>
		<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin: 0 0 22px;">
			<tr>
				<td align="center" bgcolor="#0B0B09" style="border-radius: 6px; border: 1px solid #DFAF67;">
					<a href="%s" style="display: inline-block; padding: 12px 24px; font-size: 14px; font-weight: 700; color: #DFAF67; text-decoration: none;">
						Acessar a GestFin
					</a>
				</td>
			</tr>
		</table>
		<p style="margin: 0 0 14px; font-size: 13px; line-height: 1.6; color: #4B5563;">
			Caso você não tenha realizado esta alteração, entre em contato imediatamente pelo suporte <b>%s</b>.<br/>
			A GestFin nunca solicita sua senha por e-mail. Não responda a esta mensagem.
		</p>
		<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color: #F4F4F4; border: 1px solid #E5E7EB; border-radius: 6px;">
			<tr>
				<td style="padding: 12px 16px; font-size: 13px; line-height: 1.6; font-weight: 700; color: #0B0B09;">
					Nunca compartilhe sua senha com outra pessoa.
				</td>
			</tr>
		</table>`,
		safeName,
		safeSite,
		safeSupport,
	)

	return MountLayoutTemplateEmail("Senha redefinida com sucesso", body, cfg)
}

func SendEmailCodeRandom(user models.User) error {
	template := RenderRecoverCodeEmail(user)
	return MountEmail(template, "[GESTFIN] Código de verificação", utils.CheckToSend(user.Email))
}

func SuccessfulRecoverPassword(user models.User) error {
	template := RenderRecoverSuccessEmail(user)
	return MountEmail(template, "[GESTFIN] Senha redefinida com sucesso", utils.CheckToSend(user.Email))
}

func MountLayoutTemplateEmail(title, body string, cfg gestfinEmailConfig) string {
	safeTitle := html.EscapeString(title)
	safeLogo := html.EscapeString(cfg.LogoURL)
	safeSite := html.EscapeString(cfg.SiteURL)
	safeSupport := html.EscapeString(cfg.SupportEmail)
	safeYear := html.EscapeString(cfg.Year)
	safeBrand := html.EscapeString(gestfinBrandName)
	displaySite := html.EscapeString(strings.TrimPrefix(strings.TrimPrefix(cfg.SiteURL, "https://"), "http://"))

	return fmt.Sprintf(`<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html lang="pt-BR" xmlns="http://www.w3.org/1999/xhtml">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8"/>
	<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
	<title>GestFin — %s</title>
	<link rel="preconnect" href="https://fonts.googleapis.com"/>
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin/>
	<link href="https://fonts.googleapis.com/css2?family=Poppins:wght@400;600;700&display=swap" rel="stylesheet"/>
</head>
<body style="margin: 0; padding: 0; width: 100%% !important; background-color: #F4F4F4; font-family: 'Poppins', 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; color: #0B0B09; -webkit-text-size-adjust: 100%%; -ms-text-size-adjust: 100%%;">
	<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color: #F4F4F4; padding: 24px 12px;">
		<tr>
			<td align="center">
				<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="max-width: 620px; background-color: #FFFFFF; border-radius: 10px; overflow: hidden; border: 1px solid #E2DCCF; box-shadow: 0 4px 18px rgba(11, 11, 9, 0.14);">
					<!-- Faixa de cabeçalho: Logo à esquerda | Divisor vertical | Título da etapa à direita -->
					<tr>
						<td bgcolor="#0B0B09" style="background-color: #0B0B09; border-bottom: 4px solid #DFAF67; padding: 22px 26px;">
							<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0">
								<tr>
									<td width="46%%" valign="middle" align="left" style="padding-right: 16px;">
										<img src="%s" width="195" alt="GESTFIN" style="display: block; max-width: 100%%; height: auto; border: 0; color: #DFAF67; font-size: 22px; font-weight: 700; letter-spacing: 2px;"/>
									</td>
									<td width="1" valign="middle" style="border-left: 1px solid rgba(223, 175, 103, 0.55); font-size: 0; line-height: 0;">&nbsp;</td>
									<td width="54%%" valign="middle" align="left" style="padding-left: 18px;">
										<div style="font-size: 11px; text-transform: uppercase; letter-spacing: 1px; color: #DFAF67; margin-bottom: 4px;">Segurança da conta</div>
										<div style="font-size: 18px; line-height: 1.3; font-weight: 700; color: #FFFFFF;">%s</div>
									</td>
								</tr>
							</table>
						</td>
					</tr>
					<!-- Card central -->
					<tr>
						<td style="padding: 32px 28px; background-color: #FFFFFF;">
							%s
						</td>
					</tr>
					<!-- Rodapé -->
					<tr>
						<td bgcolor="#0B0B09" style="background-color: #0B0B09; border-top: 2px solid #DFAF67; padding: 20px 26px; text-align: center; font-size: 12px; line-height: 1.6; color: #F4F4F4;">
							<div style="margin-bottom: 6px;">
								Acesse a plataforma: <a href="%s" style="color: #DFAF67; text-decoration: none; font-weight: 700;">%s</a>
								&nbsp;|&nbsp;
								Suporte: <a href="mailto:%s" style="color: #DFAF67; text-decoration: none; font-weight: 600;">%s</a>
							</div>
							<div style="color: #CFCBC0;">Copyright &copy; %s %s</div>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>`,
		safeTitle,
		safeLogo,
		safeTitle,
		body,
		safeSite,
		displaySite,
		safeSupport,
		safeSupport,
		safeYear,
		safeBrand,
	)
}
