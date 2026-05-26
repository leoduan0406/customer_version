package logic

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"customer-version-manager/backend/internal/model"
	"customer-version-manager/backend/internal/svc"

	"github.com/extrame/xls"
)

type CustomerImportLogic struct {
	ctx *svc.ServiceContext
}

func NewCustomerImportLogic(ctx *svc.ServiceContext) *CustomerImportLogic {
	return &CustomerImportLogic{ctx: ctx}
}

func (l *CustomerImportLogic) ImportFromXLS(r *http.Request) (int, error) {
	file, _, err := r.FormFile("file")
	if err != nil {
		return 0, fmt.Errorf("failed to get file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return 0, err
	}

	tmpFile := "/tmp/import.xls"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return 0, err
	}

	xlFile, err := xls.Open(tmpFile, "")
	if err != nil {
		return 0, fmt.Errorf("failed to open xls: %w", err)
	}

	sheet := xlFile.GetSheet(0)
	if sheet == nil {
		return 0, fmt.Errorf("no sheet found")
	}

	count := 0
	for i := 1; i <= int(sheet.MaxRow); i++ {
		row := sheet.Row(i)

		customer := &model.Customer{
			KeyID:     row.Col(0),
			LicNo:     row.Col(1),
			Timestamp: row.Col(2),
			Ver:       row.Col(3),
			UpVer:     row.Col(4),
			Customer:  row.Col(5),
		}

		if customer.KeyID == "" && customer.Customer == "" {
			continue
		}

		if err := l.ctx.CustomerModel.Insert(customer); err == nil {
			count++
		}
	}

	return count, nil
}