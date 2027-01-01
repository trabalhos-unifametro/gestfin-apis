package emails

import (
	"gestfin-apis/models"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderRecoverCodeEmailEscapesAndFormats(t *testing.T) {
	t.Setenv("SUPPORT_EMAIL", `suporte+<img src=x>@rafaelleonan.com.br`)
	user := models.User{
		Name:         `<script>alert("xss")</script> Carlos`,
		Email:        "carlos@example.com",
		CodeRecovery: "94821",
	}

	rendered := RenderRecoverCodeEmail(user)

	if strings.Contains(rendered, `<script>alert("xss")</script>`) {
		t.Fatalf("expected user name to be HTML-escaped")
	}
	if !strings.Contains(rendered, `&lt;script&gt;alert(&#34;xss&#34;)&lt;/script&gt; Carlos`) {
		t.Fatalf("expected escaped user name in rendered HTML")
	}
	if strings.Contains(rendered, `<img src=x>`) {
		t.Fatalf("expected SUPPORT_EMAIL to be HTML-escaped")
	}
	for _, expected := range []string{
		"Código para recuperação de senha",
		"5 dígitos",
		"24 horas",
		"Não compartilhe este código com ninguém.",
		"border-left: 1px solid",
		"#0B0B09",
		"#DFAF67",
		"GestFin — Educação Financeira",
	} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("expected rendered code email to contain %q", expected)
		}
	}
}

func TestRenderRecoverSuccessEmailAndOptionalPreview(t *testing.T) {
	user := models.User{
		Name:         "Rafael Leonan",
		Email:        "demo@gestfin.rafaelleonan.com.br",
		CodeRecovery: "58392",
	}

	codeHTML := RenderRecoverCodeEmail(user)
	successHTML := RenderRecoverSuccessEmail(user)

	if !strings.Contains(successHTML, "Sua senha foi redefinida com sucesso!") {
		t.Fatalf("expected confirmation message in success email")
	}

	previewDir := os.Getenv("GENERATE_EMAIL_PREVIEW_DIR")
	if previewDir != "" {
		if err := os.MkdirAll(previewDir, 0o755); err != nil {
			t.Fatalf("failed to create preview dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(previewDir, "gestfin-code.html"), []byte(codeHTML), 0o644); err != nil {
			t.Fatalf("failed to write gestfin-code.html: %v", err)
		}
		if err := os.WriteFile(filepath.Join(previewDir, "gestfin-success.html"), []byte(successHTML), 0o644); err != nil {
			t.Fatalf("failed to write gestfin-success.html: %v", err)
		}
	}
}
