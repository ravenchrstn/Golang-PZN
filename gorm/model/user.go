package model

import "time"

type User struct {
	// kalau ID nya int, maka primary_key akan membuat autoIncrement juga
	ID          string    `gorm:"primary_key;column:id;<-:create"`
	Password    string    `gorm:"column:password"`
	Name        Name      `gorm:"column:name;embedded"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	Information string    `gorm:"-"` // benar-benar tidak apa-apain
}

func (user *User) TableName() string {
	// nama table yang kita custom sendiri
	// dipanggil sekali saat dibuat
	return "users"
}

type Name struct {
	FirstName  string `gorm:"column:first_name"`
	MiddleName string `gorm:"column:middle_name"`
	LastName   string `gorm:"column:last_name"`
}

type UserLog struct {
	// aku rasa baiknya kita pakai "column:" biar tidak salah
	ID        int    `gorm:"primary_key"`
	UserID    string `gorm:"column:user_id"`
	Action    string
	CreatedAt int64 `gorm:"autoCreateTime:milli;<-:create"`
	UpdatedAt int64 `gorm:"autoCreateTime:milli;autoUpdateTime:milli"`
}
