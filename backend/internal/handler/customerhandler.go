package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"customer-version-manager/backend/internal/logic"
	"customer-version-manager/backend/internal/svc"
)

type CustomerHandler struct {
	svcCtx *svc.ServiceContext
}

func NewCustomerHandler(svcCtx *svc.ServiceContext) *CustomerHandler {
	return &CustomerHandler{svcCtx: svcCtx}
}

func (h *CustomerHandler) ListHandler(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")
	keyid := r.URL.Query().Get("keyid")
	customer := r.URL.Query().Get("customer")
	ver := r.URL.Query().Get("ver")
	upVer := r.URL.Query().Get("up_ver")

	page := 1
	pageSize := 10

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
		pageSize = ps
	}

	l := logic.NewCustomerListLogic(h.svcCtx)
	data, total, err := l.FindAll(page, pageSize, keyid, customer, ver, upVer)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":  0,
		"msg":   "success",
		"data":  data,
		"total": total,
	})
}

func (h *CustomerHandler) ImportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", 405)
		return
	}

	l := logic.NewCustomerImportLogic(h.svcCtx)
	count, err := l.ImportFromXLS(r)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 1,
			"msg":  err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":  0,
		"msg":   fmt.Sprintf("success, imported %d records", count),
		"count": count,
	})
}