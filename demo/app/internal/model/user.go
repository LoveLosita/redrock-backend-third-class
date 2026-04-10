package model

import "time"

// User 是课堂 demo 的核心数据模型。
// 这里让同一个结构同时承担 JSON 返回和 GORM 映射职责，避免为了 demo 额外拆太多对象层次。
type User struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement"`

	Name  string `json:"name" gorm:"size:64;not null"`
	Email string `json:"email" gorm:"size:128;not null;uniqueIndex"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
