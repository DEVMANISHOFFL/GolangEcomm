package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestInitDB(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://manishdevoffl:manishdevoffl@localhost:5432/ecommerce?sslmode=disable")

	if err := InitDB(); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer DB.Close()

	var now time.Time
	err := DB.QueryRow(context.Background(), "SELECT now()").Scan(&now)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("DB time is %s", now.String())

}
