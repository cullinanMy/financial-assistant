package config

import (
	"flag"
	"log"
	"path/filepath"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Environment string `env:"ENVIRONMENT" env-default:"development"`
	DataDir     string `env:"DATA_DIR" env-default:"./pb_data"`
	AutoMigrate bool   `env:"AUTO_MIGRATE" env-default:"true"`
	Otp         OTPConfig
	Bot         BotConfig `yaml:"bot"`
	Aisha       AishaConfig
	Gemini      GeminiConfig
	CronTexts   CronTextsConfig
}

type GeminiConfig struct {
	ApiKey string `env:"GEMINI_API_KEY" env-default:""`
	ApiUrl string `env:"GEMINI_API_URL" env-default:""`
}
type CronTextsConfig struct {
	URL string `env:"CRON_TEXTS_URL" env-default:""`
}

type BotConfig struct {
	Token string `env:"BOT_TOKEN" env-default:""`
}

type AishaConfig struct {
	ApiKey string `env:"AISHA_API_KEY" env-default:""`
	ApiUrl string `env:"AISHA_API_URL" env-default:"https://back.aisha.group/api/v1/stt/post/"`
}

type OTPConfig struct {
	Username string `env:"OTP_USERNAME" env-default:""`
	Secret   string `env:"OTP_SECRET_KEY" env-default:""`
	ApiUrl   string `env:"OTP_API_URL" env-default:""`
}

var instance *Config
var once sync.Once

func GetConfig() *Config {
	once.Do(func() {
		log.Print("Gathering config")

		instance = &Config{}

		rootPath := flag.String("root_path", ".", "Root path")
		autoMigrate := flag.Bool("auto_migrate", true, "Enable auto migrations")
		flag.Parse()

		envFilePath := filepath.Join(*rootPath, ".env")
		absEnvFilePath, err := filepath.Abs(envFilePath)
		if err != nil {
			log.Printf("Failed to get absolute path for .env: %v", err)
			absEnvFilePath = envFilePath
		}

		if err := cleanenv.ReadConfig(absEnvFilePath, instance); err != nil {
			yamlFilePath := filepath.Join(*rootPath, "config.yaml")
			if err := cleanenv.ReadConfig(yamlFilePath, instance); err != nil {
				helpText := "Smart-arena project"
				help, _ := cleanenv.GetDescription(instance, &helpText)
				log.Print(help)
				log.Println("Application is starting with default config")
			}
		}

		if err := cleanenv.ReadEnv(instance); err != nil {
			log.Printf("Failed to read environment variables: %v", err)
		}

		if *autoMigrate {
			instance.AutoMigrate = *autoMigrate
		}

		if instance.Bot.Token == "" {
			log.Fatal("BOT_TOKEN is required but not provided")
		}
	})
	return instance
}
