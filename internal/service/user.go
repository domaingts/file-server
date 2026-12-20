package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/domaingts/file-server/internal/entity"
	"github.com/domaingts/file-server/internal/repository"
)

var (
	ErrUserID = errors.New("invalid user id")
)

type UserService struct {
	db         *sql.DB
	cachedUser atomic.Pointer[entity.User]
}

func NewUserSerivce(db *sql.DB) *UserService {
	return &UserService{
		db: db,
	}
}

func (u *UserService) loadUser(ctx context.Context) (*entity.User, error) {
	if user := u.cachedUser.Load(); user != nil {
		return user, nil
	}
	user, err := repository.GetUser(ctx, u.db)
	if err != nil {
		return nil, err
	}
	u.cachedUser.Store(&user)
	return &user, nil
}

func (u *UserService) CheckUser(ctx context.Context, hashKey []byte) (bool, error) {
	storedUser, err := u.loadUser(ctx)
	if err != nil {
		return false, err
	}
	if subtle.ConstantTimeCompare(hashKey, storedUser.HashKey) != 1 {
		return false, nil
	}
	if storedUser.CreatedAt.UTC().AddDate(0, 0, 30).After(time.Now().UTC()) {
		return true, nil
	}
	var rawPassword [64]byte
	_, err = rand.Read(rawPassword[:])
	if err != nil {
		return false, err
	}
	defer clear(rawPassword[:])
	base64Pass := make([]byte, base64.RawURLEncoding.EncodedLen(len(rawPassword)))
	passwordHash := sha256.Sum256(base64.RawURLEncoding.AppendEncode(base64Pass[:0], rawPassword[:]))
	defer clear(base64Pass)

	newUser := entity.User{ID: storedUser.ID + 1, HashKey: passwordHash[:], CreatedAt: time.Now().UTC()}
	err = repository.StoreUser(ctx, u.db, newUser)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			if latest, getErr := repository.GetUser(ctx, u.db); getErr == nil {
				u.cachedUser.Store(&latest)
				slog.Info("password cache refreshed", "id", latest.ID)
			}
			return false, nil
		}
		return false, err
	}
	u.cachedUser.Store(&newUser)
	slog.Info("password rotated", "id", newUser.ID, "password", string(base64Pass))
	return false, nil
}
