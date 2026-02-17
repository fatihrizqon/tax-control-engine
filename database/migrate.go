package database

import (
	"github.com/fatihrizqon/tax-control-engine/internal/entity"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&entity.User{}, &entity.Session{}, &entity.Credential{})
	seedDefaultUser(db)
}
