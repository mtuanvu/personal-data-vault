package db

import (
	"context"
	"fmt"
	"log"
	"mtuanvu/personal-data-vault/internal/platform/config"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	//lấy DNS
	connStr := config.NewConfig().DNS()

	//config cho gorm
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var err error
	//mở kết lối với postgres qua gorm
	DB, err = gorm.Open(postgres.New(postgres.Config{
		DSN: connStr,
	}), config)

	if err != nil {
		return fmt.Errorf("error opening DB connection: %w", err)
	}

	//lấy object gốc *sql.DB để config connection pool
	sqlDB, err := DB.DB()

	if err != nil {
		return fmt.Errorf("error getting sql.DB: %w", err)
	}

	//connection pool
	sqlDB.SetMaxOpenConns(50)                  //số connection mở tối đa cùng 1 lúc
	sqlDB.SetMaxIdleConns(10)                  //số connection nhàn rỗi dữ lại trong pool
	sqlDB.SetConnMaxLifetime(30 * time.Minute) //thời gian sống tối đa cho mỗi connection
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)  //thời gian connection nhàn rỗi được giữ trước khi đóng

	//thời gian ping thử DB trong 5 giây để kiểm tra kết nối
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return fmt.Errorf("DB ping error: %w", err)
	}

	log.Println("Connected")

	return nil
}
