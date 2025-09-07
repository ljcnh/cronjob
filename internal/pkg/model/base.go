package model

import "time"

type BaseModel struct {
	ID        uint64 `gorm:"column:id;autoIncrement;comment:主键" json:"-"`
	UUID      string `gorm:"column:uuid;type:varchar(64);not null;default:'';comment:uuid" json:"uuid"`
	CreatedAt uint64 `gorm:"column:created_at;type:bigint;not null;autoCreateTime:milli;comment:创建时间戳-毫秒" json:"created_at"`
	UpdatedAt uint64 `gorm:"column:updated_at;type:bigint;not null;autoUpdateTime:milli;comment:更新时间戳-毫秒" json:"updated_at"`
	CreatedBy string `gorm:"column:created_by;type:varchar(36);not null;comment:创建者的 username" json:"created_by"`
	UpdatedBy string `gorm:"column:updated_by;type:varchar(36);not null;comment:更新者的 username" json:"updated_by"`
}

// Now 获取当前时间戳（毫秒）
func Now() int64 {
	return time.Now().UnixMilli()
}
