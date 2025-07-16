// package migrations
package main

import (
	"fmt"
	"log"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/alandavd/calart/calartapi/internal/domain"
	"github.com/alandavd/calart/calartapi/pkg/config"
)

func main() {
	config := config.LoadConfigFlags()

	db, err := gorm.Open(postgres.Open(fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%d sslmode=%s",
		config.PostgreSQLUser(),
		config.PostgreSQLPassword(),
		config.PostgreSQLName(),
		config.PostgreSQLHost(),
		config.PostgreSQLPort(),
		config.PostgreSQLSSLMode())), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal(err)
	}

	m := gormigrate.New(db, gormigrate.DefaultOptions, migrations)

	fmt.Printf("config.MigrationsAction(); %+v", config.MigrationsAction())

	switch config.MigrationsAction() {
	case "migrate":
		if err := m.Migrate(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
	case "rollback":
		if err := m.RollbackLast(); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
	}

	log.Println("Operations performed successfully")
}

var migrations = []*gormigrate.Migration{
	// {
	// 	ID: "",
	// 	Migrate: func(tx *gorm.DB) error {
	// 		return nil
	// 	},
	// 	Rollback: func(tx *gorm.DB) error {
	// 		return nil
	// 	},
	// },
	{
		ID: "0001_15072025_create_uuid_extension",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec(`DROP EXTENSION IF EXISTS "uuid-ossp"`).Error
		},
	},
	{
		ID: "0002_15072025_base_models",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&domain.Dog{}, &domain.Report{}, &domain.User{}, &domain.Alert{}); err != nil {
				return err
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if err := tx.Migrator().DropTable(&domain.Dog{}, &domain.Report{}, &domain.User{}, &domain.Alert{}); err != nil {
				return err
			}
			return nil
		},
	},
	{
		ID: "0003_15072025_create_postgis_extension",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec(`CREATE EXTENSION IF NOT EXISTS "postgis"`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec(`DROP EXTENSION IF EXISTS "postgis"`).Error
		},
	},
	{
		ID: "0004_15072025_create_cube_extension",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec(`CREATE EXTENSION IF NOT EXISTS "cube"`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec(`DROP EXTENSION IF EXISTS "cube"`).Error
		},
	},
	{
		ID: "0005_15072025_create_earthdistance_extension",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec(`CREATE EXTENSION IF NOT EXISTS "earthdistance"`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec(`DROP EXTENSION IF EXISTS "earthdistance"`).Error
		},
	},
}
