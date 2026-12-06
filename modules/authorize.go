package modules

import (
	"errors"
	"log"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"

	"github.com/golang-jwt/jwt/v5"
)

// SessionDuration is how long a session JWT, and the cookie holding it, lasts.
const SessionDuration = 3 * 24 * time.Hour

// tokenClockLeeway is how far in the future a token's not-before time may be.
// Tokens are used the moment they are issued, so without leeway a clock that
// steps back (an NTP correction, a VM or container clock resync) or skew
// between instances rejects a fresh login.
const tokenClockLeeway = time.Minute

func ValidateToken(signedToken string, privateKey string) (err error) {
	token, err := jwt.ParseWithClaims(
		signedToken,
		&models.Payload{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(privateKey), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithLeeway(tokenClockLeeway),
	)
	if err != nil {
		return
	}
	claims, ok := token.Claims.(*models.Payload)
	if !ok {
		err = errors.New("Couldn't parse claims.")
		return
	} else if claims.ExpiresAt == nil || claims.NotBefore == nil {
		err = errors.New("Claims not present.")
		return
	}
	now := time.Now()
	if claims.ExpiresAt.Time.Before(now) {
		err = errors.New("Token has expired.")
		return
	}
	if claims.NotBefore.Time.After(now.Add(tokenClockLeeway)) {
		err = errors.New("Token has not begun.")
		return
	}

	return
}

func ParseToken(signedToken string, privateKey string) (*models.Payload, error) {

	token, err := jwt.ParseWithClaims(
		signedToken,
		&models.Payload{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(privateKey), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithLeeway(tokenClockLeeway),
	)
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*models.Payload)
	if !ok {
		err = errors.New("Couldn't parse claims")
		return nil, err
	} else if claims.ExpiresAt == nil || claims.NotBefore == nil {
		err = errors.New("Claims not present.")
		return nil, err
	}
	now := time.Now()
	if claims.ExpiresAt.Time.Before(now) {
		err = errors.New("Token has expired.")
		return nil, err
	}
	if claims.NotBefore.Time.After(now.Add(tokenClockLeeway)) {
		err = errors.New("Token has not begun.")
		return nil, err
	}

	claims.AuthToken, err = openPlexToken(privateKey, claims.PlexToken)
	if err != nil {
		return nil, err
	}
	return claims, nil

}

// CreateAdminToken creates an admin session JWT bound to the admin session
// epoch, so raising the epoch (files.EndAdminSessions) ends it.
func CreateAdminToken(username string, epoch int) (string, error) {
	return createSessionToken(username, true, "", epoch)
}

// CreateToken creates a new JWT token used to validate a users session. Valid for three days by default.
func CreateToken(username string, admin bool, authtoken string) (string, error) {
	return createSessionToken(username, admin, authtoken, 0)
}

func createSessionToken(username string, admin bool, authtoken string, adminEpoch int) (string, error) {

	PrivateKey, err := files.GetPrivateKey()
	if err != nil {
		log.Println("Failed to load JWT Token settings. Error: ")
		log.Println(err)
		return "", errors.New("Failed to load JWT Token settings.")
	}

	duration := time.Now().Add(SessionDuration)

	token, _, err := createTokenWithEpoch(PrivateKey, username, admin, authtoken, duration, adminEpoch)
	if err != nil {
		log.Println("Failed to create session token. Error: ")
		log.Println(err)
		return "", errors.New("Failed to create session token.")
	}

	return token, nil
}

// CreateToken creates a new token for a specific username and duration
func CreateTokenTwo(PrivateKey string, username string, admin bool, authtoken string, duration time.Time) (token string, payload models.Payload, err error) {
	return createTokenWithEpoch(PrivateKey, username, admin, authtoken, duration, 0)
}

func createTokenWithEpoch(PrivateKey string, username string, admin bool, authtoken string, duration time.Time, adminEpoch int) (token string, payload models.Payload, err error) {
	token = ""
	payload = models.Payload{}
	err = nil

	payload, err = NewPayload(username, admin, authtoken, duration)
	if err != nil {
		return token, payload, err
	}

	if admin {
		payload.AdminEpoch = adminEpoch
	}

	payload.PlexToken, err = sealPlexToken(PrivateKey, authtoken)
	if err != nil {
		return token, payload, err
	}

	tokenUnsigned := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	token, err = tokenUnsigned.SignedString([]byte(PrivateKey))

	return token, payload, err
}
