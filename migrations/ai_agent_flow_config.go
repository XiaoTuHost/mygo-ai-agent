package migrations

import "time"

//type AIAgentFlowConfig struct {
//	ID       int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
//	AgentID  int64 `gorm:"not null;column:agent_id" json:"agent_id"`
//	ClientID int64 `gorm:"not null;column:client_id" json:"client_id"`
//	Sequence int   `gorm:"not null;column:sequence" json:"sequence"`
//
//	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
//}
//
//// 复合唯一索引 (agent_id, client_id, sequence)
//func (AIAgentFlowConfig) TableName() string {
//	return "ai_agent_flow_config"
//}

// or

type AIAgentFlowConfig struct {
	ID int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`

	AgentID  int64 `gorm:"not null;column:agent_id;uniqueIndex:uk_agent_client_seq" json:"agent_id"`
	ClientID int64 `gorm:"not null;column:client_id;uniqueIndex:uk_agent_client_seq" json:"client_id"`
	Sequence int   `gorm:"not null;column:sequence;uniqueIndex:uk_agent_client_seq" json:"sequence"`

	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

func (AIAgentFlowConfig) TableOptions() map[string]string {
	return map[string]string{}
}
