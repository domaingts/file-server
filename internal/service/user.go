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

type UserService struct {
	db         *sql.DB
	cachedUser atomic.Pointer[entity.User]
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{
		db: db,
	}
}

func (u *UserService) LoadOrCreateUser(ctx context.Context) error {
	user, err := repository.GetUser(ctx, u.db)
	if err == nil {
		u.cachedUser.Store(&user)
		return nil
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		return err
	}
	password, err := createNewPassword()
	if err != nil {
		return err
	}
	defer clear(password)

	passHash := sha256.Sum256(password)

	newUser := entity.User{ID: 1, HashKey: passHash[:], CreatedAt: time.Now().UTC()}
	created, err := u.createNewUser(ctx, newUser)
	if err != nil {
		return err
	}
	if created {
		slog.Info("new password", "id", newUser.ID, "password", string(password))
	}
	return nil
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

func (u *UserService) createNewUser(ctx context.Context, user entity.User) (bool, error) {
	err := repository.StoreUser(ctx, u.db, user)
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
	u.cachedUser.Store(&user)
	return true, nil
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

	password, err := createNewPassword()
	if err != nil {
		return false, err
	}
	defer clear(password)

	passHash := sha256.Sum256(password)

	newUser := entity.User{ID: storedUser.ID + 1, HashKey: passHash[:], CreatedAt: time.Now().UTC()}
	created, err := u.createNewUser(ctx, newUser)
	if err != nil {
		return false, err
	}
	if created {
		slog.Info("password rotated", "id", newUser.ID, "password", string(password))
	}
	return false, nil
}

func createNewPassword() ([]byte, error) {
	var rawPassword [64]byte
	_, err := rand.Read(rawPassword[:])
	if err != nil {
		return nil, err
	}
	defer clear(rawPassword[:])
	return base64.RawURLEncoding.AppendEncode(make([]byte, base64.RawURLEncoding.EncodedLen(len(rawPassword)))[:0], rawPassword[:]), nil
}
