package migrations

import "time"

type AIClientConfig struct {
	ID int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`

	SourceType string `gorm:"size:32;not null;column:source_type" json:"source_type"`
	SourceID   string `gorm:"size:64;not null;index:idx_source_id;column:source_id" json:"source_id"`

	TargetType string `gorm:"size:32;not null;column:target_type" json:"target_type"`
	TargetID   string `gorm:"size:64;not null;index:idx_target_id;column:target_id" json:"target_id"`

	ExtParam string `gorm:"size:1024;column:ext_param" json:"ext_param"`

	Status int8 `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"autoCreateTime;column:create_time" json:"create_time"`
	UpdateTime time.Time `gorm:"autoUpdateTime;column:update_time" json:"update_time"`
}

func (AIClientConfig) TableName() string {
	return "ai_client_config"
}
