package migrations

import "time"

type AIClientToolMCP struct {
	ID      int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	McpID   string `gorm:"size:64;not null;uniqueIndex:uk_mcp_id;column:mcp_id" json:"mcp_id"`
	McpName string `gorm:"size:50;not null;column:mcp_name" json:"mcp_name"`

	TransportType   string `gorm:"size:20;not null;column:transport_type" json:"transport_type"`
	TransportConfig string `gorm:"size:1024;column:transport_config" json:"transport_config"`

	RequestTimeout int `gorm:"column:request_timeout;default:180" json:"request_timeout"`

	Status int8 `gorm:"type:tinyint(1);default:1;column:status" json:"status"`

	CreateTime time.Time `gorm:"autoCreateTime;column:create_time" json:"create_time"`
	UpdateTime time.Time `gorm:"autoUpdateTime;column:update_time" json:"update_time"`
}

func (AIClientToolMCP) TableName() string {
	return "ai_client_tool_mcp"
}
