package config

import (
	"encoding/base64"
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

	_ = godotenv.Load()

	parseKey := func(val string) error {
		if val == "" {
			return nil
		}
		decoded, err := base64.StdEncoding.DecodeString(val)
		if err != nil {
			return fmt.Errorf("некорректный base64 ключ: %w", err)
		}
		flags.CookieSecret = decoded
		return nil
	}

	if envKey := os.Getenv("COOKIE_SIGNING_KEY"); envKey != "" {
		if err := parseKey(envKey); err != nil {
			return Flags{}, err
		}
	}

	fs.Func("CookieSecret", "Ключ подписи cookie в Base64", parseKey)

	fs.Parse(args)

	return flags, nil
}
