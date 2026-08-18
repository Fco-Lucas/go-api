package config

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

// Config centraliza todas as configurações da aplicação.
// Um único lugar para saber o que a aplicação precisa para rodar.
type Config struct {
	AppPort     string
	AppEnv      string
	DatabaseURL string
}

// Load carrega as variáveis do .env e mapeia para a struct.
// Em produção o .env não existe — as variáveis já estão no ambiente.
func Load() Config {
	// Se não achar o .env não estoura — em produção é o comportamento esperado
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from environment")
	}

	return Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		AppEnv:      getEnv("APP_ENV", "development"),
		DatabaseURL: getEnv("DATABASE_URL", "./products.db"),
	}
}

func setupLogger(env string) {
	var handler slog.Handler

	if env == "production" {
		// Produção — JSON para ferramentas de observabilidade
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		// Desenvolvimento — texto legível no terminal
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	// Define o logger padrão global — slog.Info(), slog.Error() etc vão usar esse
	slog.SetDefault(slog.New(handler))
}

// Addr formata o endereço do servidor no padrão que o http.Server espera.
func (c Config) Addr() string {
	return fmt.Sprintf(":%s", c.AppPort)
}

// IsDevelopment facilita checar o ambiente em outros lugares se necessário.
func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

// getEnv lê a variável de ambiente e retorna o fallback se não existir.
// Nunca deixa uma configuração sem valor.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
