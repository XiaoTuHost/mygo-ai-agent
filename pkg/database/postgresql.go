package database

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"mygo-ai-agent/config"
	"sync"
	"time"
)

var (
	pgsqlDb   *gorm.DB
	pgsqlOnce sync.Once
)

func InitPostgresDB() *gorm.DB {
	pgsqlOnce.Do(func() {
		cfg := config.Get().Postgresql
		dsn := fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode, cfg.TimeZone,
		)

		pgsqlDb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			panic(err)
		}

		// 设置连接池
		sqlDB, err := pgsqlDb.DB()
		if err != nil {
			panic(err)
		}

		sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
		sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
		sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大生命周期
	})

	return pgsqlDb
}

func GetPgsqlDB() *gorm.DB {
	if pgsqlDb == nil {
		panic("❌ database not initialized")
	}
	return pgsqlDb
}
