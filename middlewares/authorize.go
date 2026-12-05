package middlewares

import (
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(admin bool) gin.HandlerFunc {
	return func(context *gin.Context) {
		config, err := files.GetConfig()
		if err != nil {
			log.Println("Failed to load Wrapperr settings. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr settings."})
			context.Abort()
			return
		}

		if config.DisableAdminPage {
			context.JSON(http.StatusForbidden, gin.H{"error": "No access."})
			context.Abort()
			return
		}

		authorizationHeader := context.GetHeader("Authorization")
		if authorizationHeader == "" {
			context.JSON(401, gin.H{"error": "Request does not contain an access token"})
			context.Abort()
			return
		}

		adminConfig, err := files.GetAdminConfig()
		if err != nil {
			log.Println("Failed to load Wrapperr admin settings. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin settings."})
			context.Abort()
			return
		}

		payload, httpStatus, err := AuthGetPayloadFromAuthorization(authorizationHeader, config, adminConfig)
		if err != nil {
			log.Println("Failed to get payload from Authorization token. Error: " + err.Error())
			context.JSON(httpStatus, gin.H{"error": err.Error()})
			context.Abort()
			return
		}

		if admin {
			adminState, _, err := files.GetAdminState()
			if err != nil {
				log.Println("Failed to load admin state. Error: " + err.Error())
				context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load admin state."})
				context.Abort()
				return
			}
			if !adminState {
				log.Println("Trying to verify admin session, but admin is not configured.")
				context.JSON(http.StatusBadRequest, gin.H{"error": "Trying to verify admin session, but admin is not configured."})
				context.Abort()
				return
			}
			if !payload.Admin {
				context.JSON(http.StatusUnauthorized, gin.H{"error": "Session is not an admin session."})
				context.Abort()
				return
			}
		} else {
			if !config.PlexAuth {
				context.JSON(http.StatusBadRequest, gin.H{"error": "Plex Auth is not enabled in the Wrapperr configuration."})
				context.Abort()
				return
			}
			if payload.Admin {
				context.JSON(http.StatusUnauthorized, gin.H{"error": "Session is an admin session."})
				context.Abort()
				return
			}
			if payload.AuthToken == "" {
				context.JSON(http.StatusUnauthorized, gin.H{"error": "Session does not have a Plex Auth Token."})
				context.Abort()
				return
			}
		}

		context.Next()
	}
}

func AuthGetPayloadFromAuthorization(authorizationHeader string, config models.WrapperrConfig, adminConfig models.AdminConfig) (payload models.Payload, httpStatus int, err error) {
	httpStatus = 200
	err = nil
	payload = models.Payload{}

	// The scheme name is case-insensitive (RFC 9110), so it is compared with
	// EqualFold and split off at the first space instead of matched as a prefix.
	scheme, credentials, _ := strings.Cut(authorizationHeader, " ")
	credentials = strings.TrimSpace(credentials)

	if strings.EqualFold(scheme, "bearer") {
		token := credentials
		payloadTwo, err := modules.ParseToken(token, config.PrivateKey)
		if err != nil {
			log.Println("Session token not accepted. Error: " + err.Error())
			return payload, http.StatusUnauthorized, errors.New("Session token not accepted. Please relog.")
		}

		payload = *payloadTwo
	} else if strings.EqualFold(scheme, "basic") {
		// HTTP Basic is single-factor: accept it only when enabled and no MFA is enrolled.
		if !config.BasicAuth || adminConfig.AdminMFASecret != "" {
			return payload, http.StatusUnauthorized, errors.New("HTTP Basic auth is not enabled.")
		}

		rawDecodedtoken, err := base64.StdEncoding.DecodeString(credentials)
		if err != nil {
			return payload, http.StatusBadRequest, errors.New("Failed to decode Base64.")
		}

		username, password, found := strings.Cut(string(rawDecodedtoken), ":")
		if !found {
			log.Println("Failed to parse basic auth header. No ':' separator.")
			return payload, http.StatusBadRequest, errors.New("Failed to parse basic auth header.")
		}

		err = modules.ValidateBasicAuth(username, password)
		if err != nil {
			log.Println("Failed to validate basic auth header. Error: " + err.Error())
			return payload, http.StatusUnauthorized, errors.New("Failed to validate basic auth header.")
		}

		_, payloadTwo, err := modules.CreateTokenTwo(config.PrivateKey, adminConfig.AdminUsername, true, "", time.Now())
		if err != nil {
			log.Println("Failed to create token. Error: " + err.Error())
			return payload, http.StatusInternalServerError, errors.New("Failed to create token.")
		}

		payload = payloadTwo
	} else {
		return payload, http.StatusUnauthorized, errors.New("No supported Authorization header.")
	}
	return
}
