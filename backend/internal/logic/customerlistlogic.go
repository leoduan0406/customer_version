package logic

import (
	"customer-version-manager/backend/internal/model"
	"customer-version-manager/backend/internal/svc"
)

type CustomerListLogic struct {
	ctx *svc.ServiceContext
}

func NewCustomerListLogic(ctx *svc.ServiceContext) *CustomerListLogic {
	return &CustomerListLogic{ctx: ctx}
}

func (l *CustomerListLogic) FindAll(page, pageSize int, keyID, customer, ver, upVer string) ([]*model.Customer, int64, error) {
	return l.ctx.CustomerModel.FindAll(page, pageSize, keyID, customer, ver, upVer)
}