package migrations

import "time"

type AIClientSystemPrompt struct {
	ID            int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	PromptID      string `gorm:"size:64;not null;uniqueIndex:uk_prompt_id;column:prompt_id" json:"prompt_id"`
	PromptName    string `gorm:"size:50;not null;column:prompt_name" json:"prompt_name"`
	PromptContent string `gorm:"type:text;not null;column:prompt_content" json:"prompt_content"`
	Description   string `gorm:"size:1024;column:description" json:"description"`

	Status int8 `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"autoCreateTime;column:create_time" json:"create_time"`
	UpdateTime time.Time `gorm:"autoUpdateTime;column:update_time" json:"update_time"`
}

func (AIClientSystemPrompt) TableName() string {
	return "ai_client_system_prompt"
}
