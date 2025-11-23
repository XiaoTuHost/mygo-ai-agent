package migrations

import "time"

type AIClientAdvisor struct {
	ID          int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	AdvisorID   string `gorm:"size:64;not null;uniqueIndex:uk_advisor_id;column:advisor_id" json:"advisor_id"`
	AdvisorName string `gorm:"size:50;not null;column:advisor_name" json:"advisor_name"`
	AdvisorType string `gorm:"size:50;not null;column:advisor_type" json:"advisor_type"`

	OrderNum int    `gorm:"column:order_num;default:0" json:"order_num"`
	ExtParam string `gorm:"size:2048;column:ext_param" json:"ext_param"`

	Status int8 `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"autoCreateTime;column:create_time" json:"create_time"`
	UpdateTime time.Time `gorm:"autoUpdateTime;column:update_time" json:"update_time"`
}

func (AIClientAdvisor) TableName() string {
	return "ai_client_advisor"
}
