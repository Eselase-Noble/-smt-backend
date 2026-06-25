package main

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	email    string
	password string
	name     string
	role     string
}

var seeds = []seedUser{
	{"admin@vigil.local", "admin1234", "Admin User", "admin"},
	{"editor@vigil.local", "editor1234", "Editor User", "editor"},
	{"viewer@vigil.local", "viewer1234", "Viewer User", "viewer"},
}

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/vigil?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	for _, u := range seeds {
		var exists bool
		pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)", u.email).Scan(&exists)
		if exists {
			fmt.Printf("skip %s (already exists)\n", u.email)
			continue
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hash %s: %v\n", u.email, err)
			continue
		}

		_, err = pool.Exec(ctx,
			`INSERT INTO users (id, email, password_hash, name, role) VALUES ($1, $2, $3, $4, $5)`,
			uuid.New(), u.email, string(hash), u.name, u.role,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "insert %s: %v\n", u.email, err)
			continue
		}
		fmt.Printf("created %s (%s) password=%s\n", u.email, u.role, u.password)
	}
}
