package repository

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"

	"github.com/domaingts/file-server/internal/entity"
)

func TestDBStoreAndQuery(t *testing.T) {
	dbPath := "./sqlite.db"
	os.Remove(dbPath)
	db, err := InitDB(t.Context(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hashKey := sha256.Sum256([]byte("1"))
	err = StoreUser(t.Context(), db, entity.User{ID: 1, HashKey: hashKey[:]})
	if err != nil {
		t.Fatal(err)
	}
	user, err := GetUser(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 1 {
		t.Fatal("user id is not 1")
	}
	if !bytes.Equal(hashKey[:], user.HashKey) {
		t.Fatal("invalid hash key")
	}
}
