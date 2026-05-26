package model

import "gorm.io/gorm"

var _ CustomerModel = (*customCustomerModel)(nil)

type Customer struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	KeyID     string `json:"keyid" gorm:"column:keyid;size:255"`
	LicNo     string `json:"licno" gorm:"column:licno;size:255"`
	Timestamp string `json:"timestamp" gorm:"column:timestamp;size:100"`
	Ver       string `json:"ver" gorm:"column:ver;size:100"`
	UpVer     string `json:"up_ver" gorm:"column:up_ver;size:100"`
	Customer  string `json:"customer" gorm:"column:customer;size:255"`
}

type CustomerModel interface {
	Insert(data *Customer) error
	FindAll(page, pageSize int, keyID, customer, ver, upVer string) ([]*Customer, int64, error)
	FindOne(id uint) (*Customer, error)
}

type customCustomerModel struct {
	db *gorm.DB
}

func NewCustomerModel(db *gorm.DB) CustomerModel {
	return &customCustomerModel{db: db}
}

func (m *customCustomerModel) Insert(data *Customer) error {
	return m.db.Create(data).Error
}

func (m *customCustomerModel) FindAll(page, pageSize int, keyID, customer, ver, upVer string) ([]*Customer, int64, error) {
	var list []*Customer
	var total int64

	query := m.db.Model(&Customer{})
	if keyID != "" {
		query = query.Where("keyid LIKE ?", "%"+keyID+"%")
	}
	if customer != "" {
		query = query.Where("customer LIKE ?", "%"+customer+"%")
	}
	if ver != "" {
		query = query.Where("ver LIKE ?", "%"+ver+"%")
	}
	if upVer != "" {
		query = query.Where("up_ver LIKE ?", "%"+upVer+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (m *customCustomerModel) FindOne(id uint) (*Customer, error) {
	var data Customer
	err := m.db.First(&data, id).Error
	if err != nil {
		return nil, err
	}
	return &data, nil
}