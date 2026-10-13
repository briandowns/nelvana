package database

import (
	"crypto/sha256"
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username     string `json:"username" gorm:"column:username"`
	Email        string `json:"email" gorm:"column:email"`
	FirstName    string `json:"first_name" gorm:"column:first_name"`
	LastName     string `json:"last_name" gorm:"column:last_name"`
	Token        string `json:"-" gorm:"column:token"`
	PasswordHash string `json:"password_hash" gorm:"column:password"`
	RoleID       int    `json:"role_id"`
	Role         Role   `json:"role" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

type Role struct {
	gorm.Model
	Name        string `json:"name" gorm:"index:name_idx,unique;not null"`
	Description string `json:"description" gorm:"not null"`
}

type SSHKey struct {
	PublicKey   string `json:"public_key" gorm:"column:public_key"`
	Fingerprint string `json:"fingerprint" gorm:"column:fingerprint"`
	UserID      uint   `json:"user_id" gorm:"column:user_id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

type Container struct {
	Name          string    `json:"name" gorm:"column:name"`
	ExecPath      string    `json:"exec_path" gorm:"column:exec_path"`
	ContainerID   string    `json:"container_id" gorm:"column:container_id"`
	Image         string    `json:"image" gorm:"column:image"`
	LastStartedAt time.Time `json:"last_started_at" gorm:"column:last_started_at"`
	LastStoppedAt time.Time `json:"last_stopped_at" gorm:"column:last_stopped_at"`
	UserID        uint      `json:"user_id" gorm:"column:user_id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Persistent    bool      `json:"persistent" gorm:"column:persistent"`
}

func (u *User) SetAPIKey() [32]byte {
	return sha256.Sum256([]byte(u.Token))
}
