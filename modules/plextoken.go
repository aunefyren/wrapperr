package modules

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

// plexTokenContext separates the key used for Plex tokens from any other use
// of private_key, and is bound to every ciphertext as additional data.
const plexTokenContext = "wrapperr plex token v1"

// plexTokenAEAD returns AES-256-GCM keyed from the private key. The JWT is
// only signed, so without this anyone holding a session could read the Plex
// token inside it.
func plexTokenAEAD(privateKey string) (cipher.AEAD, error) {
	key := sha256.Sum256([]byte(plexTokenContext + "\x00" + privateKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// sealPlexToken encrypts a Plex token for the session JWT. An empty token stays
// empty (admin sessions carry none).
func sealPlexToken(privateKey string, plexToken string) (string, error) {
	if plexToken == "" {
		return "", nil
	}
	aead, err := plexTokenAEAD(privateKey)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nonce, nonce, []byte(plexToken), []byte(plexTokenContext))
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// openPlexToken decrypts a token made by sealPlexToken.
func openPlexToken(privateKey string, sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	data, err := base64.RawURLEncoding.DecodeString(sealed)
	if err != nil {
		return "", errors.New("Plex token claim is not valid base64.")
	}
	aead, err := plexTokenAEAD(privateKey)
	if err != nil {
		return "", err
	}
	if len(data) < aead.NonceSize() {
		return "", errors.New("Plex token claim is too short.")
	}
	nonce, ciphertext := data[:aead.NonceSize()], data[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, ciphertext, []byte(plexTokenContext))
	if err != nil {
		return "", errors.New("Plex token claim could not be decrypted.")
	}
	return string(plain), nil
}
