package models

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Different types of error returned by the VerifyToken function
var (
	ErrInvalidToken = errors.New("token is invalid")
	ErrExpiredToken = errors.New("token has expired")
)

// Valid checks if the token payload is valid or not
func (payload *Payload) Valid() (err error) {
	now := time.Now()
	if payload.RegisteredClaims.ExpiresAt.Time.Before(now) {
		err = errors.New("Token has expired.")
		return
	}
	if payload.RegisteredClaims.NotBefore.Time.After(now) {
		err = errors.New("Token has not begun.")
		return
	}
	return nil
}

type Payload struct {
	jwt.RegisteredClaims
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Admin    bool      `json:"admin"`
	// AuthToken is the user's Plex token. It is never serialized as is: the
	// JWT carries it encrypted in PlexToken, so the session cookie does not
	// reveal it. Tokens from older versions held it in a plain "authtoken"
	// claim, which is ignored, so those sessions must sign in again.
	AuthToken string `json:"-"`
	PlexToken string `json:"pt,omitempty"`
	// AdminEpoch is the admin SessionEpoch the token was issued under. An
	// admin token is only accepted while it matches the stored value.
	AdminEpoch int `json:"ae,omitempty"`
}

type JWTMaker struct {
	secretKey string
}
