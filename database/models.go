package database

import (
	"crypto/sha256"
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system with associated fields and relationships.
type User struct {
	gorm.Model
	Username     string `json:"username" gorm:"column:username"`
	Email        string `json:"email" gorm:"column:email"`
	FirstName    string `json:"first_name" gorm:"column:first_name"`
	LastName     string `json:"last_name" gorm:"column:last_name"`
	Token        string `json:"-" gorm:"column:token"`
	PasswordHash string `json:"-" gorm:"column:password"`
	RoleID       uint   `json:"-" gorm:"column:role_id"`
	Role         Role   `json:"-" gorm:"foreignKey:RoleID;constraint:OnDelete:CASCADE"`
}

// Role represents a user role in the system with a name and description.
type Role struct {
	gorm.Model
	Name        string `json:"name" gorm:"index:name_idx,unique;not null"`
	Description string `json:"description" gorm:"not null"`
}

// SSHKey represents an SSH key associated with a user.
type SSHKey struct {
	gorm.Model
	PublicKey   string `json:"public_key" gorm:"column:public_key"`
	Fingerprint string `json:"fingerprint" gorm:"column:fingerprint"`
	UserID      uint   `json:"user_id" gorm:"column:user_id;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

// Image represents a container image in the system.
type Image struct {
	gorm.Model
	Name    string `json:"name" gorm:"column:name;uniqueIndex:idx_group_img_n_ver"`
	Version string `json:"version" gorm:"column:version;uniqueIndex:idx_group_img_n_ver"`
	Linux   bool   `json:"linux" gorm:"column:linux"`
}

// Container represents a container associated with a user.
type Container struct {
	gorm.Model
	Name          string    `json:"name" gorm:"column:name"`
	ExecPath      string    `json:"exec_path" gorm:"column:exec_path"`
	ContainerID   string    `json:"container_id" gorm:"column:container_id"`
	Persistent    bool      `json:"persistent" gorm:"column:persistent"`
	Active        bool      `json:"active" gorm:"column:active"`
	LastStartedAt time.Time `json:"last_started_at" gorm:"column:last_started_at"`
	LastStoppedAt time.Time `json:"last_stopped_at" gorm:"column:last_stopped_at"`
	SSHKeyID      uint      `json:"-" gorm:"column:ssh_key_id;uniqueIndex"`
	SSHKey        *SSHKey   `json:"-" gorm:"foreignKey:SSHKeyID;constraint:OnDelete:CASCADE"`
	ImageID       uint      `json:"-" gorm:"column:image_id;uniqueIndex"`
	Image         *Image    `json:"-" gorm:"foreignKey:ImageID;constraint:OnDelete:CASCADE"`
}

// SetAPIKey generates a SHA-256 hash of the user's token.
func (u *User) SetAPIKey() [32]byte {
	return sha256.Sum256([]byte(u.Token))
}
