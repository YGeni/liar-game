package model

import "time"

// 角色常量
const (
	// RolePlayer 普通玩家
	RolePlayer = "player"
	// RoleAdministrator 管理员
	RoleAdministrator = "administrator"
)

// User 用户模型，对应数据库 users 表
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Uid       string    `gorm:"column:uid;type:varchar(64);uniqueIndex;not null" json:"uid"`
	Account   string    `gorm:"column:account;type:varchar(255);uniqueIndex;not null" json:"account"`
	Password  string    `gorm:"column:password;type:varchar(255);not null" json:"-"`
	Nickname  string    `gorm:"column:nickname;type:varchar(255);not null" json:"nickname"`
	Role      string    `gorm:"column:role;type:varchar(64);not null;default:player" json:"role"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
