package emails

import (
	"fmt"
	"gestfin-apis/models"
	"gestfin-apis/utils"
	"html"
	"strings"
)

func SendEmailCodeRandom(user models.User) error {
	chars := strings.Split(user.CodeRecovery, "")
	for len(chars) < 5 {
		chars = append(chars, "-")
	}
	safeName := html.EscapeString(user.Name)

	body := fmt.Sprintf(`
		<h2 style="margin: 0 0 20px; font-size: 22px; font-weight: 700; color: #0B0B09; text-align: center;">
			Recuperação de senha
		</h2>
		<p style="margin: 0 0 8px; font-size: 16px; color: #1F2937;">Olá, <b>%s</b>!</p>
		<p style="margin: 0 0 24px; font-size: 15px; line-height: 1.6; color: #374151;">
			Abaixo está o seu código de identificação de <b>5 dígitos</b> para recuperar sua senha na <b>GestFin</b>:
		</p>
		<table role="presentation" cellpadding="0" cellspacing="0" width="100%%" style="background-color: #F4F4F4; border: 2px solid #0B0B09; border-radius: 10px; margin: 0 auto 24px;">
			<tr align="center" valign="middle" style="height: 64px; color: #0B0B09; font-size: 26px; font-weight: 700;">
				<td style="padding: 12px 8px;">%s</td>
				<td style="padding: 12px 8px;">%s</td>
				<td style="padding: 12px 8px;">%s</td>
				<td style="padding: 12px 8px;">%s</td>
				<td style="padding: 12px 8px;">%s</td>
			</tr>
		</table>
		<div style="text-align: center; font-size: 13px; line-height: 1.7; color: #374151; background-color: #FDF8EE; border: 1px solid #DFAF67; border-radius: 8px; padding: 14px 16px;">
			<div style="font-weight: 700; color: #0B0B09;">Este código expira após 24 horas.</div>
			<div>Nunca compartilhe este código com outra pessoa.</div>
			<div>Nunca compartilhe sua senha com outra pessoa.</div>
		</div>`,
		safeName,
		html.EscapeString(chars[0]), html.EscapeString(chars[1]), html.EscapeString(chars[2]),
		html.EscapeString(chars[3]), html.EscapeString(chars[4]),
	)

	template := MountLayoutTemplateEmail("Código de verificação", body)
	return MountEmail(template, "[GESTFIN] Código de verificação", utils.CheckToSend(user.Email))
}

func SuccessfulRecoverPassword(user models.User) error {
	safeName := html.EscapeString(user.Name)

	body := fmt.Sprintf(`
		<h2 style="margin: 0 0 20px; font-size: 22px; font-weight: 700; color: #0B0B09; text-align: center;">
			Senha redefinida com sucesso
		</h2>
		<p style="margin: 0 0 12px; font-size: 16px; color: #1F2937; text-align: center;">Olá, <b>%s</b>!</p>
		<p style="margin: 0 0 24px; font-size: 15px; line-height: 1.6; color: #374151; text-align: center;">
			Sua senha na <b>GestFin</b> foi redefinida com sucesso. Você já pode acessar sua conta normalmente.
		</p>
		<div style="text-align: center; font-size: 13px; line-height: 1.7; color: #0B0B09; background-color: #FDF8EE; border: 1px solid #DFAF67; border-radius: 8px; padding: 14px 16px; font-weight: 700;">
			Caso você não tenha realizado esta alteração, entre em contato imediatamente.<br/>
			Nunca compartilhe sua senha com outra pessoa.
		</div>`,
		safeName,
	)

	template := MountLayoutTemplateEmail("Senha redefinida", body)
	return MountEmail(template, "[GESTFIN] Senha redefinida com sucesso", utils.CheckToSend(user.Email))
}

func MountLayoutTemplateEmail(title, body string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8"/>
	<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
	<title>GestFin — %s</title>
</head>
<body style="margin: 0; padding: 0; background-color: #F4F4F4; font-family: 'Segoe UI', Arial, Helvetica, sans-serif; color: #0B0B09;">
	<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background-color: #F4F4F4; padding: 24px 12px;">
		<tr>
			<td align="center">
				<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width: 560px; background-color: #FFFFFF; border-radius: 16px; overflow: hidden; box-shadow: 0 6px 20px rgba(11, 11, 9, 0.12);">
					<tr>
						<td style="background-color: #0B0B09; border-bottom: 3px solid #DFAF67; padding: 28px 24px; text-align: center;">
							<img src="https://gestfin.rafaelleonan.com.br/icons/Icon-192.png" width="56" height="56" alt="GestFin" style="display: block; margin: 0 auto 10px; border-radius: 12px;" />
							<div style="font-size: 24px; font-weight: 700; color: #DFAF67; letter-spacing: 2px;">GESTFIN</div>
							<div style="margin-top: 4px; font-size: 11px; color: #F4F4F4; letter-spacing: 2px; text-transform: uppercase;">
								Educação Financeira
							</div>
						</td>
					</tr>
					<tr>
						<td style="padding: 32px 28px;">
							%s
						</td>
					</tr>
					<tr>
						<td style="background-color: #0B0B09; border-top: 2px solid #DFAF67; padding: 18px 24px; text-align: center; font-size: 12px; color: #F4F4F4;">
							<div style="margin-bottom: 6px;"><a href="https://gestfin.rafaelleonan.com.br" style="color: #DFAF67; text-decoration: none; font-weight: 600;">gestfin.rafaelleonan.com.br</a></div>
							<div>Copyright © GestFin · Educação Financeira</div>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>`, html.EscapeString(title), body)
}
