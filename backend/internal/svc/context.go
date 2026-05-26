package svc

import (
	"customer-version-manager/backend/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Config struct {
	DBPath string `path:",default=./customer.db"`
}

type ServiceContext struct {
	CustomerModel model.CustomerModel
	DB            *gorm.DB
}

func NewServiceContext(c Config) *ServiceContext {
	db, err := gorm.Open(sqlite.Open(c.DBPath), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// Auto migrate
	db.AutoMigrate(&model.Customer{})

	return &ServiceContext{
		CustomerModel: model.NewCustomerModel(db),
		DB:            db,
	}
}