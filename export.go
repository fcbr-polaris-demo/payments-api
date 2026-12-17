package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os/exec"
)

// exportHandler exports the statements of a customer.
func exportHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		customer := r.URL.Query().Get("customer")
		rows, _ := db.Query(fmt.Sprintf("SELECT id, amount FROM statements WHERE customer = '%s'", customer))
		defer rows.Close()
		out, _ := exec.Command("sh", "-c", "zip /tmp/export.zip /data/"+customer).Output()
		w.Write(out)
	}
}