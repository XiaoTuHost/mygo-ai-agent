package migrations

import "time"

type AIAgent struct {
	ID          int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	AgentID     string `gorm:"size:64;not null;uniqueIndex:uk_agent_id;column:agent_id" json:"agent_id"`
	AgentName   string `gorm:"size:50;not null;column:agent_name" json:"agent_name"`
	Description string `gorm:"size:255;column:description" json:"description"`
	Channel     string `gorm:"size:32;column:channel" json:"channel"`
	Status      int8   `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	// 时间字段：允许 GORM 自动维护
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}

func (AIAgent) TableName() string {
	return "ai_agent"
}
