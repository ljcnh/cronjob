package model

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const TableNameSystemConfig = "system_config"

type SystemConfig struct {
	BaseModel
	ConfigKey    string `gorm:"column:config_key;type:varchar(100);not null;uniqueIndex:uk_config_key;comment:配置键" json:"config_key"`
	ConfigValue  string `gorm:"column:config_value;type:text;not null;comment:配置值" json:"config_value"`
	ConfigType   string `gorm:"column:config_type;type:enum('string','number','boolean','json');not null;default:'string';comment:配置类型" json:"config_type"`
	Description  string `gorm:"column:description;type:text;default:'';comment:配置描述" json:"description"`
	DefaultValue string `gorm:"column:default_value;type:text;default:'';comment:默认值" json:"default_value"`
	Editable     bool   `gorm:"column:editable;type:tinyint(1);not null;default:1;comment:是否可编辑" json:"editable"`
	Version      uint   `gorm:"column:version;type:int unsigned;not null;default:1;comment:版本号" json:"version"`
}

func (*SystemConfig) TableName() string {
	return TableNameSystemConfig
}

func (s *SystemConfig) UUIDPrefix() string {
	return "sys_conf"
}

func (s *SystemConfig) BeforeCreate(tx *gorm.DB) (err error) {
	if s.UUID == "" {
		s.UUID = fmt.Sprintf("%s_%s", s.UUIDPrefix(), strings.ReplaceAll(uuid.NewString(), "-", ""))
	}
	return
}

type ConfigType string

const (
	ConfigTypeString  ConfigType = "string"
	ConfigTypeNumber  ConfigType = "number"
	ConfigTypeBoolean ConfigType = "boolean"
	ConfigTypeJSON    ConfigType = "json"
)

var SystemConfigColumns = struct {
	UUID         string
	CreatedAt    string
	UpdatedAt    string
	CreatedBy    string
	UpdatedBy    string
	ConfigKey    string
	ConfigValue  string
	ConfigType   string
	Description  string
	DefaultValue string
	Editable     string
	Version      string
}{
	UUID:         "uuid",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	CreatedBy:    "created_by",
	UpdatedBy:    "updated_by",
	ConfigKey:    "config_key",
	ConfigValue:  "config_value",
	ConfigType:   "config_type",
	Description:  "description",
	DefaultValue: "default_value",
	Editable:     "editable",
	Version:      "version",
}
