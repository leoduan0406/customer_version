package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"customer-version-manager/backend/internal/handler"
	"customer-version-manager/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

var configFile = flag.String("f", "etc/config.yaml", "the config file")

type Config struct {
	Host string
	Port int
	Database struct {
		DSN string
	}
}

func main() {
	flag.Parse()

	var c Config
	conf.MustLoad(*configFile, &c)

	svcCtx := svc.NewServiceContext(svc.Config{
		DBPath: c.Database.DSN,
	})

	h := handler.NewCustomerHandler(svcCtx)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	fmt.Printf("Starting server at %s\n", addr)

	// CORS middleware
	corsHandler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	mux := http.NewServeMux()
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

	log.Fatal(http.ListenAndServe(addr, corsHandler(mux)))
}