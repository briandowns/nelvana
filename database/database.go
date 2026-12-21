// Package database provides access to the database and defines the data models for users, SSH keys, and containers.
package database

import (
	"errors"
	"fmt"

	"github.com/briandowns/nelvana/config"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrRecordNotFound = gorm.ErrRecordNotFound
	ErrLockHeld       = errors.New("lock already held by another instance")
	ErrUnlockFailed   = errors.New("failed to release cursor lock")
)

// DB represents the database connection and provides methods for interacting
// with the database.
type DB struct {
	db *gorm.DB
}

// New creates a new database connection based on the provided configuration
// and logger. It supports MySQL, PostgreSQL, and SQLite databases. It also
// runs migrations to create necessary tables.
func New(config *config.Config) (*DB, error) {
	var db *gorm.DB
	var err error

	switch config.Database.Type {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			config.Database.User, config.Database.Pass, config.Database.Host,
			config.Database.Port, config.Database.Name)

		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	case "postgres":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			config.Database.Host, config.Database.User, config.Database.Pass, config.Database.Name, config.Database.Port)

		db, err = gorm.Open(postgres.New(postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: true,
		}), &gorm.Config{})
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(config.Database.Path), &gorm.Config{})
	default:
		return nil, errors.New("unsupported database type")
	}
	if err != nil {
		return nil, err
	}

	d := DB{
		db: db,
	}

	if err := d.migrate(); err != nil {
		return nil, err
	}

	return &d, nil
}

// migrate runs the Gorm migration functionality
// to create tables or run nondestructive ALTER
// statements.
func (d *DB) migrate() error {
	if err := d.db.AutoMigrate(
		&Role{},
		&User{},
		&Image{},
		&SSHKey{},
		&Container{},
	); err != nil {
		return err
	}

	return nil
}

// NewRole creates a new role in the database within a transaction.
func (d *DB) NewRole(role *Role) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(role).Error
	})
}

// Roles returns a list of all roles in the database.
func (d *DB) Roles() ([]Role, error) {
	var roles []Role
	if err := d.db.Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// RoleByID returns a role by its ID from the database.
func (d *DB) RoleByID(id int) (*Role, error) {
	var role Role
	if err := d.db.Table("roles").Find(&role, id).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

// RoleByName returns a role by its name from the database.
func (d *DB) RoleByName(name string) (*Role, error) {
	var role Role
	if err := d.db.Table("roles").Find(&role, "name = ?", name).Error; err != nil {
		return nil, err
	}

	return &role, nil
}

// RoleUpdate updates a role's name and description in the database within a transaction.
func (d *DB) RoleUpdate(name string, role *Role) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Exec("UPDATE roles SET name = ?, description = ? WHERE name = ?", role.Name, role.Description, name).Error
	})
}

// RoleDelete deletes a role from the database by its ID.
func (d *DB) RoleDelete(id int) error {
	return d.db.Table("roles").Delete(&Role{}, id).Error
}

// NewUser creates a new user in the database within a transaction.
func (d *DB) NewUser(user *User) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(user).Error
	})
}

// Users returns a list of all users in the database, preloading their associated roles and SSH keys.
func (d *DB) Users() ([]User, error) {
	var users []User
	if err := d.db.Preload(clause.Associations).Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// UserByID returns a user by their ID from the database, preloading their associated roles and SSH keys.
func (d *DB) UserByID(id uint) (*User, error) {
	var user User
	if err := d.db.Table("users").Find(&user, id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UserByUsername returns a user by their username from the database, preloading their associated roles and SSH keys.
func (d *DB) UserByUsername(username string) (*User, error) {
	var user User
	if err := d.db.Table("users").Find(&user, "username = ?", username).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UserRole returns a user by their role ID from the database.
func (d *DB) UserRole(roleID uint) (*User, error) {
	var user User
	if err := d.db.Preload(clause.Associations).Find(&user, "role_id = ?", roleID).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UserByToken returns a user by their token from the database, preloading their associated roles and SSH keys.
func (d *DB) UserByToken(token string) (*User, error) {
	var user User
	if err := d.db.Preload(clause.Associations).Where("token = ?", token).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UserUpdate
// func (d *DB) UserUpdate(username string, user *User) error {
// 	return d.db.Transaction(func(tx *gorm.DB) error {
// 		return tx.Exec("UPDATE users SET role_id = (SELECT id FROM roles WHERE name = ?), status = ? WHERE username = ?", user.Role.Name, user.Status, username).Error
// 	})
// }

// UserDelete deletes a user from the database by their ID.
func (d *DB) UserDelete(id int) error {
	return d.db.Table("users").Delete(&User{}, id).Error
}

// NewSSHKey creates a new SSH key in the database within a transaction.
func (d *DB) NewSSHKey(sshKey *SSHKey) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(sshKey).Error
	})
}

// SSHKeys returns a list of all SSH keys in the database.
func (d *DB) SSHKeys() ([]SSHKey, error) {
	var sshKeys []SSHKey
	if err := d.db.Find(&sshKeys).Error; err != nil {
		return nil, err
	}

	return sshKeys, nil
}

// SSHKeyByID returns an SSH key by its ID from the database.
func (d *DB) SSHKeyByID(id uint) (*SSHKey, error) {
	var sshKey SSHKey
	if err := d.db.Table("ssh_keys").Find(&sshKey, id).Error; err != nil {
		return nil, err
	}

	return &sshKey, nil
}

// SSHKeysByUserID returns a list of SSH keys associated with a given user ID from the database.
func (d *DB) SSHKeysByUserID(uid uint) ([]SSHKey, error) {
	var keys []SSHKey
	if err := d.db.Where("user_id = ?", uid).Order("id").Find(&keys).Error; err != nil {
		return nil, err
	}

	return keys, nil
}

// SSHKeyByFingerprint returns an SSH key by its fingerprint from the database.
func (d *DB) SSHKeyByFingerprint(fingerprint string) (*SSHKey, error) {
	var sshKey SSHKey
	if err := d.db.Table("ssh_keys").Find(&sshKey, "fingerprint = ?", fingerprint).Error; err != nil {
		return nil, err
	}

	return &sshKey, nil
}

// SSHKeyByUsername returns an SSH key associated with a given username from the database.
func (d *DB) SSHKeyByUsername(username string) (*SSHKey, error) {
	var sshKey SSHKey
	if err := d.db.Table("ssh_keys").
		Select("ssh_keys.user_id, ssh_keys.public_key, ssh_keys.fingerprint").
		Joins("JOIN users ON users.id = ssh_keys.user_id").
		Where("users.username = ?", username).
		First(&sshKey).Error; err != nil {
		return nil, err
	}

	return &sshKey, nil
}

// SSHKeyUpdate updates the given key based on the UserID.
func (d *DB) SSHKeyUpdate(sshKey *SSHKey) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Exec("UPDATE ssh_keys SET fingerprint = ?, public_key = ? WHERE id = ?", sshKey.Fingerprint, sshKey.PublicKey, sshKey.UserID).Error
	})
}

// SSHKeyDelete deletes an SSH key from the database by its ID.
func (d *DB) SSHKeyDelete(id uint) error {
	return d.db.Table("ssh_keys").Delete(&SSHKey{}, id).Error
}

// NewContainer creates a new container in the database within a transaction.
func (d *DB) NewContainer(container *Container) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(container).Error
	})
}

// Containers returns a list of all containers in the database.
func (d *DB) Containers() ([]Container, error) {
	var containers []Container
	if err := d.db.Preload(clause.Associations).Find(&containers).Error; err != nil {
		return nil, err
	}
	return containers, nil
}

// ContainerByName returns a container by its name from the database.
func (d *DB) ContainerByName(name string) (*Container, error) {
	var container Container
	if err := d.db.Preload(clause.Associations).Find(&container, name).Error; err != nil {
		return nil, err
	}

	return &container, nil
}

// ContainerByID returns a container by its ID from the database.
func (d *DB) ContainerByID(id int) (*Container, error) {
	var container Container
	if err := d.db.Preload(clause.Associations).Find(&container, id).Error; err != nil {
		return nil, err
	}

	return &container, nil
}

// ContainerByUserID returns a container associated with a given user ID from the database.
func (d *DB) ContainerByUserID(userID uint) (*Container, error) {
	var container Container
	if err := d.db.Table("containers").Find(&container, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}

	return &container, nil
}

func (d *DB) ContainersByUserID(userID uint) ([]Container, error) {
	var containers []Container
	if err := d.db.Table("containers").
		Joins("JOIN ssh_keys ON ssh_keys.id = containers.ssh_key_id").
		Find(&containers, "ssh_keys.user_id = ?", userID).Error; err != nil {
		return nil, err
	}

	return containers, nil
}

// ContainerBySSHKeyID returns a container associated with a given SSH key ID from the database.
func (d *DB) ContainerBySSHKeyID(keyID uint) (*Container, error) {
	var c Container
	if err := d.db.Preload(clause.Associations).Where("ssh_key_id = ?", keyID).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (d *DB) ContainerUpdateActive(id uint, active bool) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Exec("UPDATE container SET active = ? WHERE id = ?", active, id).Error
	})
}

// ContainerUpdate
// func (d *DB) ContainerUpdate(sshKey *SSHKey) error {
// 	return d.db.Transaction(func(tx *gorm.DB) error {
// 		return tx.Exec("UPDATE container SET fingerprint = ?, public_key = ? WHERE id = ?", sshKey.Fingerprint, sshKey.PublicKey, sshKey.UserID).Error
// 	})
// }

// ContainerDelete deletes a container from the database by its ID.
func (d *DB) ContainerDelete(id uint) error {
	return d.db.Table("containers").Delete(&Container{}, id).Error
}

// NewImage creates a new image in the database within a transaction.
func (d *DB) NewImage(image *Image) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(image).Error
	})
}

// Images returns a slice of all images in the database.
func (d *DB) Images() ([]Image, error) {
	var images []Image
	if err := d.db.Find(&images).Error; err != nil {
		return nil, err
	}

	return images, nil
}

// ImageByID returns an image by its ID from the database.
func (d *DB) ImageByID(id int) (*Image, error) {
	var image Image
	if err := d.db.Table("images").Find(&image, id).Error; err != nil {
		return nil, err
	}

	return &image, nil
}

// ImageByName returns an image by its name from the database.
func (d *DB) ImageByName(name string) (*Image, error) {
	var image Image
	if err := d.db.Table("images").Find(&image, "name = ?", name).Error; err != nil {
		return nil, err
	}

	return &image, nil
}

// ImageUpdate updates an image's name, version, and Linux status in the database within a transaction.
func (d *DB) ImageUpdate(name string, image *Image) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		return tx.Exec("UPDATE images SET name = ?, version = ? WHERE name = ?", image.Name, image.Version, name).Error
	})
}

// ImageDelete deletes an image from the database by its ID.
func (d *DB) ImageDelete(id int) error {
	return d.db.Table("images").Delete(&Role{}, id).Error
}
