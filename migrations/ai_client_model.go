package migrations

import "time"

type AIModel struct {
	ID        int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ModelID   string `gorm:"size:64;not null;uniqueIndex:uk_model_id;column:model_id" json:"model_id"`
	ApiID     string `gorm:"size:64;not null;index:idx_api_config_id;column:api_id" json:"api_id"`
	ModelName string `gorm:"size:64;not null;column:model_name" json:"model_name"`
	ModelType string `gorm:"size:32;not null;column:model_type" json:"model_type"`

	Status int8 `gorm:"type:tinyint;default:1;index:idx_status;column:status" json:"status"`

	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}

func (AIModel) TableName() string {
	return "ai_client_model"
}
