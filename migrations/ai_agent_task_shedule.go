package migrations

import "time"

type AIAgentTaskSchedule struct {
	ID             int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	AgentID        int64  `gorm:"not null;index:idx_agent_id;column:agent_id" json:"agent_id"`
	TaskName       string `gorm:"size:64;column:task_name" json:"task_name"`
	Description    string `gorm:"size:255;column:description" json:"description"`
	CronExpression string `gorm:"size:50;not null;column:cron_expression" json:"cron_expression"`
	TaskParam      string `gorm:"type:text;column:task_param" json:"task_param"`
	Status         int8   `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}

func (AIAgentTaskSchedule) TableName() string {
	return "ai_agent_task_schedule"
}
