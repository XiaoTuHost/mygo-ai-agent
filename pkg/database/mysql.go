package database

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"mygo-ai-agent/config"
	"mygo-ai-agent/migrations"
	"sync"
	"time"
)

var (
	db   *gorm.DB
	once sync.Once
)

func InitMySQL() *gorm.DB {
	once.Do(func() {
		cfg := config.Get().MySQL
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.Database,
		)
		gormConfig := &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}
		var err error
		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
		if err != nil {
			panic(err)
		}
		sqlDB, err := db.DB()
		if err != nil {
			panic(err)
		}
		// todo 连接池

		sqlDB.SetConnMaxLifetime(time.Hour)
	})
	return db
}

func GetDB() *gorm.DB {
	if db == nil {
		panic("❌ database not initialized")
	}
	return db
}

func AutoMigrate() {
	if db == nil {
		panic("❌ database not initialized")
	}
	db.AutoMigrate(
		&migrations.AIAgent{},
		&migrations.AIAgentTaskSchedule{},
		&migrations.AIAgentFlowConfig{},
		&migrations.AIClientApi{},
		&migrations.AIClient{},
		&migrations.AIModel{},
		&migrations.AIClientAdvisor{},
		&migrations.AIClientSystemPrompt{},
		&migrations.AIClientToolMCP{},
		&migrations.AIClientConfig{},
	)
}
