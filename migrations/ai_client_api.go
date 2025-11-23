package migrations

import "time"

type AIClientApi struct {
	ID              int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ApiID           string `gorm:"size:64;not null;uniqueIndex:uk_api_id;column:api_id" json:"api_id"`
	BaseURL         string `gorm:"size:255;not null;column:base_url" json:"base_url"`
	ApiKey          string `gorm:"size:255;not null;column:api_key" json:"api_key"`
	CompletionsPath string `gorm:"size:255;not null;column:completions_path" json:"completions_path"`
	EmbeddingsPath  string `gorm:"size:255;not null;column:embeddings_path" json:"embeddings_path"`

	Status int8 `gorm:"type:tinyint;default:1;index:idx_status;column:status" json:"status"`

	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}

func (AIClientApi) TableName() string {
	return "ai_client_api"
}
