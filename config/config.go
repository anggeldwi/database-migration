package config

import (
	"log"

	"github.com/spf13/viper"
)

type App struct {
	AppPort string `json:"app_port"`
}

type PsqlEmrDB struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
	SslMode  string `json:"ssl_mode"`
}

type PsqlSimrsDB struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"db_name"`
	SslMode  string `json:"ssl_mode"`
}

type Config struct {
	App       App
	PsqlEmrDB PsqlEmrDB
	PsqlSimrsDB PsqlSimrsDB
}

func InitConfig() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Println("Warning: .env file not found, fallback ke environment variables")
	}
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort: viper.GetString("APP_PORT"),
		},
		PsqlEmrDB: PsqlEmrDB{
			Host:     viper.GetString("DATABASE_EMR_HOST"),
			Port:     viper.GetString("DATABASE_EMR_PORT"),
			User:     viper.GetString("DATABASE_EMR_USER"),
			Password: viper.GetString("DATABASE_EMR_PASSWORD"),
			DBName:   viper.GetString("DATABASE_EMR_NAME"),
			SslMode:  viper.GetString("DATABASE_EMR_SSL_MODE"),
		},
		PsqlSimrsDB: PsqlSimrsDB{
			Host:     viper.GetString("DATABASE_SIMRS_HOST"),
			Port:     viper.GetString("DATABASE_SIMRS_PORT"),
			User:     viper.GetString("DATABASE_SIMRS_USER"),
			Password: viper.GetString("DATABASE_SIMRS_PASSWORD"),
			DBName:   viper.GetString("DATABASE_SIMRS_NAME"),
			SslMode:  viper.GetString("DATABASE_SIMRS_SSL_MODE"),
		},
	}
}

func (c *Config) GetEmrDSN() string {
	db := c.PsqlEmrDB
	return "host=" + db.Host +
		" port=" + db.Port +
		" user=" + db.User +
		" password=" + db.Password +
		" dbname=" + db.DBName +
		" sslmode=" + db.SslMode
}

func (c *Config) GetSimrsDSN() string {
	db := c.PsqlSimrsDB
	return "host=" + db.Host +
		" port=" + db.Port +
		" user=" + db.User +
		" password=" + db.Password +
		" dbname=" + db.DBName +
		" sslmode=" + db.SslMode
}
