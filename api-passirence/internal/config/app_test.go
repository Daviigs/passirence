package config

import (
	"reflect"
	"strings"
	"testing"
)

func limparAmbiente(t *testing.T) {
	t.Helper()
	for _, k := range []string{"APP_ENV", "PORT", "DATABASE_URL", "CORS_ORIGINS", "WHATSAPP_API_URL"} {
		t.Setenv(k, "")
	}
}

func TestLoadAppConfigPadroesDeDesenvolvimento(t *testing.T) {
	limparAmbiente(t)
	t.Setenv("DATABASE_URL", "postgres://u:s@localhost:5432/passirence")

	cfg, err := LoadAppConfig()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Env != EnvDevelopment || cfg.Addr() != ":8080" || cfg.IsProduction() {
		t.Fatalf("padrões errados: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.CORSOrigins, []string{"http://localhost:4200"}) {
		t.Fatalf("CORS padrão errado: %v", cfg.CORSOrigins)
	}
}

func TestLoadAppConfigLeVariaveis(t *testing.T) {
	limparAmbiente(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "9000")
	t.Setenv("DATABASE_URL", "postgres://u:s@db:5432/passirence")
	t.Setenv("CORS_ORIGINS", "https://a.com.br, https://b.com.br ,")

	cfg, err := LoadAppConfig()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !cfg.IsProduction() || cfg.Addr() != ":9000" || cfg.DatabaseURL != "postgres://u:s@db:5432/passirence" {
		t.Fatalf("valores errados: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.CORSOrigins, []string{"https://a.com.br", "https://b.com.br"}) {
		t.Fatalf("CORS errado: %v", cfg.CORSOrigins)
	}
}

func TestLoadAppConfigErros(t *testing.T) {
	casos := []struct {
		nome     string
		env      map[string]string
		esperado string
	}{
		{"sem DATABASE_URL", map[string]string{}, "DATABASE_URL é obrigatória"},
		{"CORS vazio em produção", map[string]string{"APP_ENV": "production", "DATABASE_URL": "x"}, "CORS_ORIGINS é obrigatória"},
		{"CORS com *", map[string]string{"DATABASE_URL": "x", "CORS_ORIGINS": "*"}, "não aceita *"},
		{"porta inválida", map[string]string{"DATABASE_URL": "x", "PORT": "abc"}, "PORT"},
		{"porta fora do intervalo", map[string]string{"DATABASE_URL": "x", "PORT": "70000"}, "PORT"},
		{"APP_ENV inválido", map[string]string{"DATABASE_URL": "x", "APP_ENV": "staging"}, "APP_ENV"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			limparAmbiente(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			_, err := LoadAppConfig()
			if err == nil || !strings.Contains(err.Error(), c.esperado) {
				t.Fatalf("esperava erro com %q, veio %v", c.esperado, err)
			}
		})
	}
}

func TestLoadWhatsAppConfigSemPadraoEmProducao(t *testing.T) {
	limparAmbiente(t)
	if cfg := LoadWhatsAppConfig(); cfg.BaseURL != "http://localhost:3001" || !cfg.Enabled {
		t.Fatalf("em development deveria usar o padrão local: %+v", cfg)
	}

	t.Setenv("APP_ENV", "production")
	if cfg := LoadWhatsAppConfig(); cfg.BaseURL != "" || cfg.Enabled {
		t.Fatalf("em production sem WHATSAPP_API_URL deveria ficar desligada: %+v", cfg)
	}

	t.Setenv("WHATSAPP_API_URL", "https://wa.interno")
	if cfg := LoadWhatsAppConfig(); cfg.BaseURL != "https://wa.interno" || !cfg.Enabled {
		t.Fatalf("deveria usar WHATSAPP_API_URL: %+v", cfg)
	}
}
