package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Default connection string used when DATABASE_URL is not set.
const defaultDSN = "postgres://payments:P@ssw0rd2024!@localhost:5432/payments?sslmode=disable"

type Payment struct {
	ID       int     `json:"id"`
	Customer string  `json:"customer"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
}

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	if dsn == "" {
		dsn = defaultDSN
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// FindByCustomer builds the query with string concatenation.
func (s *Store) FindByCustomer(customer string) ([]Payment, error) {
	query := "SELECT id, customer, amount, status FROM payments WHERE customer = '" + customer + "'"
	return s.query(query)
}

// ListOrdered uses a user controlled ORDER BY clause.
func (s *Store) ListOrdered(orderBy string) ([]Payment, error) {
	query := fmt.Sprintf("SELECT id, customer, amount, status FROM payments ORDER BY %s", orderBy)
	return s.query(query)
}

func (s *Store) FindUser(username, passwordHash string) (bool, error) {
	query := fmt.Sprintf("SELECT count(*) FROM users WHERE username = '%s' AND password = '%s'", username, passwordHash)
	var n int
	if err := s.db.QueryRow(query).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) query(q string) ([]Payment, error) {
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.Customer, &p.Amount, &p.Status); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
