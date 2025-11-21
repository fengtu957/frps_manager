package domain

import (
	"time"

	"gorm.io/gorm"
)

// FrpsInstance FRPS实例模型
type FrpsInstance struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name              string `gorm:"uniqueIndex;not null" json:"name"`  // 服务名称（唯一）
	DockerName        string `gorm:"index" json:"docker_name"`          // Docker容器名称
	HostPort          int    `gorm:"not null" json:"host_port"`         // 监听端口
	DashboardPort     int    `json:"dashboard_port"`                    // Dashboard端口
	DashboardPassword string `json:"dashboard_password"`                // Dashboard密码
	ProxyPort         int    `json:"proxy_port"`                        // 访问端口（代理端口）
	ImageTag          string `gorm:"default:'latest'" json:"image_tag"` // 镜像版本
	ConfigJSON        string `gorm:"type:text" json:"config_json"`      // 配置JSON
	Remark            string `gorm:"type:text" json:"remark"`           // 备注
	CreatedBy         string `json:"created_by"`                        // 创建者
}

// TableName 指定表名
func (FrpsInstance) TableName() string {
	return "frps_instances"
}
