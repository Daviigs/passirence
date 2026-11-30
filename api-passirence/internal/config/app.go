package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Ambientes aceitos em APP_ENV.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

const (
	defaultPort        = "8080"
	defaultCORSOrigins = "http://localhost:4200"
)

// AppConfig reúne a configuração da API lida do ambiente.
type AppConfig struct {
	Env         string
	Port        string
	DatabaseURL string
	CORSOrigins []string
}

// IsProduction indica se APP_ENV=production.
func (c AppConfig) IsProduction() bool {
	return c.Env == EnvProduction
}

// Addr devolve o endereço para o servidor HTTP escutar (ex.: ":8080").
func (c AppConfig) Addr() string {
	return ":" + c.Port
}

// LoadAppConfig lê e valida as variáveis de ambiente da API.
//
// APP_ENV       — development (padrão) ou production
// PORT          — porta HTTP (padrão 8080)
// DATABASE_URL  — conexão com o PostgreSQL (obrigatória, sem padrão: a senha nunca fica no código)
// CORS_ORIGINS  — origens liberadas, separadas por vírgula
//
//	(padrão http://localhost:4200 só em development; obrigatória em production)
func LoadAppConfig() (AppConfig, error) {
	env := strings.ToLower(getenv("APP_ENV", EnvDevelopment))

	cfg := AppConfig{
		Env:         env,
		Port:        getenv("PORT", defaultPort),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}

	var errs []error

	switch env {
	case EnvDevelopment, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV %q inválido (use development ou production)", env))
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL é obrigatória (ex.: postgres://usuario:senha@localhost:5432/passirence?sslmode=disable)"))
	}

	if !portaValida(cfg.Port) {
		errs = append(errs, fmt.Errorf("PORT %q inválida (use um número entre 1 e 65535)", cfg.Port))
	}

	origens := os.Getenv("CORS_ORIGINS")
	if strings.TrimSpace(origens) == "" {
		if env == EnvProduction {
			errs = append(errs, errors.New("CORS_ORIGINS é obrigatória em production (ex.: https://seu-dominio.com.br)"))
		} else {
			origens = defaultCORSOrigins
		}
	}
	cfg.CORSOrigins = splitList(origens)
	for _, o := range cfg.CORSOrigins {
		if o == "*" {
			errs = append(errs, errors.New("CORS_ORIGINS não aceita *: a API usa credenciais, liste as origens"))
			break
		}
	}

	return cfg, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func portaValida(p string) bool {
	n := 0
	for _, r := range p {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
		if n > 65535 {
			return false
		}
	}
	return p != "" && n >= 1
}
