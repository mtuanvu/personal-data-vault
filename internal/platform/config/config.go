package config

import (
	"fmt"
	"mtuanvu/personal-data-vault/internal/pkg"
)

// dùng để gom các biến config liên quan đến database
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// dùng để gom các cấu hình khác vào cùng 1 chỗ
type Config struct {
	DB DatabaseConfig
}

// là constructor để tạo mới config
// trả về con trỏ config vì config nó có thể to lên tránh copy gây tốn bộ nhớ
func NewConfig() *Config {
	return &Config{
		DB: DatabaseConfig{
			Host:     pkg.GetEnv("POSTGRES_HOST", "localhost"),
			Port:     pkg.GetEnv("POSTGRES_PORT", "5432"),
			User:     pkg.GetEnv("POSTGRES_USER", "root"),
			Password: pkg.GetEnv("POSTGRES_PASSWORD", "123456"),
			DBName:   pkg.GetEnv("POSTGRES_DB", "postgres"),
			SSLMode:  pkg.GetEnv("POSTGRES_SSLMODE", "disable"),
		},
	}
}

// nó là method của struct Config
// trả về một chuỗi DNS để truyền vào gorm. truyền vào tool migrate
func (c *Config) DNS() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DB.Host, c.DB.Port, c.DB.User, c.DB.Password, c.DB.DBName, c.DB.SSLMode, //c.Db.. là các truy cập vào field trong struct DatabaseConfig
	)
}
