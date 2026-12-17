package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	store, err := NewStore(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Printf("database not available: %v", err)
	}

	api := &API{store: store}

	r := gin.Default()

	r.POST("/login", api.Login)
	r.GET("/payments", api.ListPayments)
	r.GET("/payments/search", api.SearchPayments)
	r.POST("/payments/import", api.ImportPayments)
	r.GET("/receipts", api.DownloadReceipt)
	r.GET("/report", api.RunReport)
	r.GET("/webhook/test", api.TestWebhook)
	r.GET("/redirect", api.Redirect)
	r.GET("/greet", api.Greet)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Fatal(r.Run(addr))
}
