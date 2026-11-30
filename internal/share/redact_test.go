package share

import (
	"strings"
	"testing"
)

func TestRedactSecrets(t *testing.T) {
	red, err := NewRedactor([]string{`\b[A-Z]{4}\d{6}[A-Z0-9]{3}\b`}) // RFC, como share.redact
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ in, want string }{
		{`export TEST_POSTGRES_DSN='postgres://ms_sys:s3cr3t@127.0.0.1:5433/db'`, `export TEST_POSTGRES_DSN='postgres://ms_sys:` + Mark + `@127.0.0.1:5433/db'`},
		{`{"command":"psql postgres://u:p4ss@h/db"}`, `{"command":"psql postgres://u:` + Mark + `@h/db"}`},
		{"llave AKIAIOSFODNN7EXAMPLE fin", "llave " + Mark + " fin"},
		{"gh: ghp_" + strings.Repeat("a1", 18), "gh: " + Mark},
		{"k=sk-ant-" + strings.Repeat("x", 30), "k=" + Mark},
		{"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.c2lnbmF0dXJlMTIz ok", "jwt " + Mark + " ok"},
		{"Authorization: Bearer abcdef1234567890xyz", "Authorization: Bearer " + Mark},
		{"DB_PASSWORD=hunter2abc", "DB_PASSWORD=" + Mark},
		{`{"client_secret":"abc123def456"}`, `{"client_secret":"` + Mark + `"}`},
		{`JWT_SECRET: "cambia-esto-ya"`, `JWT_SECRET: "` + Mark + `"`},
		{"apiKey: x9y8z7w6", "apiKey: " + Mark},
		{"escribe a ana.lopez@empresa.com.mx", "escribe a " + Mark},
		{"-----BEGIN RSA PRIVATE KEY-----\nMIIE\nabc\n-----END RSA PRIVATE KEY-----", Mark},
		{"cliente XAXX010101000 timbrado", "cliente " + Mark + " timbrado"},
		{"MP APP_USR-1234567890123456-abcdefabcdef", "MP " + Mark},

		{`S="C:/Users/Alfonso Andrade/AppData/Local/Temp/x"`, `S="~/AppData/Local/Temp/x"`},
		{`{"cmd":"cd C:\Users\Ana López\repo && go test"}`, `{"cmd":"cd ~\repo && go test"}`},
		{"cd /c/Users/ana/repo", "cd ~/repo"},
		{"cd /home/ana/repo y /Users/bob/x", "cd ~/repo y ~/x"},
		// Lo que no es secreto se queda.
		{"internal/domain/users/handler.go: ok", "internal/domain/users/handler.go: ok"},
		{"internal/domain/auth/services/auth_service.go: valida", "internal/domain/auth/services/auth_service.go: valida"},
		{`"internal/config/secrets_test.go":"9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"`, `"internal/config/secrets_test.go":"9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"`},
		{"Tokens: 1.2M nuevos", "Tokens: 1.2M nuevos"},
		{"token_budget: 500000", "token_budget: 500000"},
		{"cache_token: 1234567", "cache_token: 1234567"},
		{"password: " + Mark, "password: " + Mark},
		{"https://github.com/acme/app/pull/12", "https://github.com/acme/app/pull/12"},
		{"postgres://localhost:5433/test", "postgres://localhost:5433/test"},
	}
	for _, c := range cases {
		got, _ := red.Redact([]byte(c.in))
		if string(got) != c.want {
			t.Errorf("Redact(%q)\n got  %q\n want %q", c.in, got, c.want)
		}
	}
	if _, n := red.Redact([]byte("a@b.co y postgres://u:p@h/x")); n != 2 {
		t.Errorf("cuenta los reemplazos: %d", n)
	}
}

func TestNewRedactorRejectsBadRegex(t *testing.T) {
	if _, err := NewRedactor([]string{"("}); err == nil {
		t.Error("una expresión rota es error")
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{"Alfonso Andrade": "alfonso-andrade", "  Ana López ": "ana-lopez", "Peña_Nieto.2": "pena-nieto-2", "": ""} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
