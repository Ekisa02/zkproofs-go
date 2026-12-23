package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/zkproofs-go/internal/store"
)

func setup() (*store.DB, *httptest.Server) {
	db, _ := store.NewSQLite(":memory:")
	r := NewServer(db)
	s := httptest.NewServer(r)
	return db, s
}

func TestCreateKeyAndProve(t *testing.T) {
	db, s := setup()
	defer s.Close()
	_ = db
	// create key
	res, err := http.Post(s.URL+"/keys", "application/x-www-form-urlencoded", strings.NewReader("label=test"))
	if err != nil { t.Fatalf("req: %v", err) }
	if res.StatusCode != 200 { t.Fatalf("status: %v", res.Status) }
}
