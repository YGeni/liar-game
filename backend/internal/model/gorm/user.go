package gorm

type User struct {
	ID       int64  `gorm:"primaryKey"`
	Account  string `gorm:"uniqueIndex"`
	Password string
	Role     string `gorm:"default:user"`
}
