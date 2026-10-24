package database

import (
	"crypto/rand"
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
	Token        string `json:"token" gorm:"column:token;unique;not null"`
	PasswordHash string `json:"-" gorm:"column:password"`
	RoleID       uint   `json:"role_id" gorm:"column:role_id"`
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
	PublicKey   string `json:"public_key" gorm:"column:public_key;uniqueIndex:idx_group_pubkey_fing"`
	Fingerprint string `json:"fingerprint" gorm:"column:fingerprint;uniqueIndex:idx_group_pubkey_fing"`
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
	SSHKeyID      uint      `json:"ssh_key_id" gorm:"column:ssh_key_id;uniqueIndex"`
	SSHKey        *SSHKey   `json:"-" gorm:"foreignKey:SSHKeyID;constraint:OnDelete:CASCADE"`
	ImageID       uint      `json:"image_id" gorm:"column:image_id;uniqueIndex"`
	Image         *Image    `json:"-" gorm:"foreignKey:ImageID;constraint:OnDelete:CASCADE"`
	LastStartedAt time.Time `json:"last_started_at" gorm:"column:last_started_at"`
	LastStoppedAt time.Time `json:"last_stopped_at" gorm:"column:last_stopped_at"`
}

// GenerateToken generates a random token for the user and assigns it to the Token field.
func (u *User) GenerateToken() {
	u.Token = rand.Text()
}
