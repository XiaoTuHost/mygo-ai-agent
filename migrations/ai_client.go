package migrations

import "time"

type AIClient struct {
	ID          int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ClientID    string `gorm:"size:64;not null;uniqueIndex:client_id;column:client_id" json:"client_id"`
	ClientName  string `gorm:"size:50;not null;column:client_name" json:"client_name"`
	Description string `gorm:"size:1024;column:description" json:"description"`
	Status      int8   `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}

func (AIClient) TableName() string {
	return "ai_client"
}
