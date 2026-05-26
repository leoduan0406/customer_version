package main

import (
	"net/http"

	"customer-version-manager/backend/internal/handler"
	"customer-version-manager/backend/internal/svc"
)

func registerRoutes(mux *http.ServeMux, h *handler.CustomerHandler) {
	mux.HandleFunc("/api/customer/version", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListHandler(w, r)
		case http.MethodPost:
			h.ImportHandler(w, r)
		default:
			http.Error(w, "Method Not Allowed", 405)
		}
	})
}

func newRouter(svcCtx *svc.ServiceContext) *http.ServeMux {
	h := handler.NewCustomerHandler(svcCtx)
	mux := http.NewServeMux()
	registerRoutes(mux, h)
	return mux
}