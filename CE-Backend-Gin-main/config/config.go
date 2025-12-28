package config

import "os"

type Config struct {
	DatabaseURL       string
	JWTSecret         string
	Port              string
	OpenAIAPIKey      string
	OpenAIBaseURL     string
	OpenAIModel       string
	WechatBotWebhook  string
	SimpleAnswerModel string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseURL:       getEnv("DATABASE_URL", "saas.db"),
		JWTSecret:         getEnv("JWT_SECRET", "change_this_secret"),
		Port:              getEnv("PORT", "8080"),
		OpenAIAPIKey:      getEnv("OPENAI_API_KEY", ""),
		OpenAIBaseURL:     getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIModel:       getEnv("OPENAI_MODEL", "gpt-3.5-turbo"),
		WechatBotWebhook:  getEnv("WECHAT_BOT_WEBHOOK", "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxxxxxxxxx"),
		SimpleAnswerModel: getEnv("SIMPLE_ANSWER_MODEL", "gpt-3.5-turbo"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
