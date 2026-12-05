package config

import (
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"os"
)

type Flags struct {
	FlagRunAddr           string
	FlagRunShorternerAddr string
	FlagFileStoragePath   string
	FlagInMemoryStorage   bool
	FlagDBDSN             string
	CookieSecret          []byte
}

func ParseFlags(args []string) (Flags, error) {
	fs := flag.NewFlagSet("shortner", flag.ContinueOnError)

	defaultAddr := "localhost:8080"
	if envAddr := os.Getenv("SERVER_ADDRESS"); envAddr != "" {
		defaultAddr = envAddr
	}

	defaultBaseURL := "http://localhost:8080"
	if envBaseURL := os.Getenv("BASE_URL"); envBaseURL != "" {
		defaultBaseURL = envBaseURL
	}

	var defaultFileStorage = ""
	if envFileStorage := os.Getenv("FILE_STORAGE_PATH"); envFileStorage != "" {
		defaultFileStorage = envFileStorage
	}

	defaultDBDSN := ""
	if envDBDSN := os.Getenv("DATABASE_DSN"); envDBDSN != "" {
		defaultDBDSN = envDBDSN
	}

	var flags Flags
	fs.StringVar(&flags.FlagRunAddr, "a", defaultAddr, "Адрес запуска http-сервера")
	fs.StringVar(&flags.FlagRunShorternerAddr, "b", defaultBaseURL, "Базовый адрес результирующего сокращённого URL")
	fs.StringVar(&flags.FlagFileStoragePath, "f", defaultFileStorage, "Путь к файлу хранилища")
	fs.BoolVar(&flags.FlagInMemoryStorage, "m", false, "Хранение в памяти")
	fs.StringVar(&flags.FlagDBDSN, "d", defaultDBDSN, "DSN подключения к БД")

	_ = fs.Parse(args)

	_ = godotenv.Load()

	cookieSigningKey := os.Getenv("COOKIE_SIGNING_KEY")
	if cookieSigningKey == "" {
		return Flags{}, errors.New("COOKIE_SIGNING_KEY is required")
	}

	key, err := base64.StdEncoding.DecodeString(cookieSigningKey)
	if err != nil {
		return Flags{}, fmt.Errorf("invalid COOKIE_SIGNING_KEY base64: %w", err)
	}

	if len(key) < 32 {
		return Flags{}, fmt.Errorf("COOKIE_SIGNING_KEY must decode to at least 32 bytes, got %d", len(key))
	}

	flags.CookieSecret = key

	return flags, nil
}
