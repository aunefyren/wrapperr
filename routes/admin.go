package routes

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/middlewares"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"
	"github.com/aunefyren/wrapperr/utilities"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
)

// API route used to retrieve the Wrapperr configuration file.
func ApiGetConfig(context *gin.Context) {
	config, err := files.GetConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr configuration."})
		context.Abort()
		return
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		context.Abort()
		return
	}

	authorizationHeader := middlewares.SessionAuthorization(context, middlewares.AdminSession)
	payload, httpStatus, err := middlewares.AuthGetPayloadFromAuthorization(authorizationHeader, config, adminConfig)
	if err != nil {
		log.Println("Failed to get payload from Authorization token. Error: " + err.Error())
		context.JSON(httpStatus, gin.H{"error": "Failed to get payload from Authorization token."})
		context.Abort()
		return
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Retrieved Wrapperr configuration." + ipString)

	context.JSON(http.StatusOK, gin.H{"data": redactConfigForAdmin(config), "message": "Retrieved Wrapperr config.", "username": payload.Username})
	return
}

// API route used to update the Wrapperr configuration file.
func ApiSetConfig(context *gin.Context) {
	// Read payload from Post input
	var config_payload models.SetWrapperrConfig
	if err := context.ShouldBindJSON(&config_payload); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	// Confirm username length
	if config_payload.DataType == "" {
		log.Println("Cannot set new config. Invalid data type received.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Data type specified is invalid."})
		context.Abort()
		return
	}

	var new_time *time.Location
	if config_payload.DataType == "wrapperr_data" {
		if _, err := utilities.ParseTrustedProxies(config_payload.WrapperrData.TrustedProxies); err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			context.Abort()
			return
		}

		location, err := time.LoadLocation(config_payload.WrapperrData.Timezone)
		if err != nil {
			log.Println("Failed to set the new time zone. Error: " + err.Error())
			context.JSON(http.StatusBadRequest, gin.H{"error": "Given time zone is invalid."})
			context.Abort()
			return
		}
		new_time = location
	}

	// The change is applied inside UpdateConfig, to the config as it is at
	// that moment, so it cannot undo a change saved meanwhile (a rotated
	// private key in particular). Errors meant for the client are set here.
	var originalRoot string
	clientError := ""
	config, err := files.UpdateConfig(func(config *models.WrapperrConfig) error {
		originalRoot = config.WrapperrRoot

		switch config_payload.DataType {
		case "tautulli_config":
			// The admin UI receives masked API keys; put the stored keys back.
			for i := range config_payload.TautulliConfig {
				apiKey, err := resolveTautulliApiKey(config_payload.TautulliConfig[i], config.TautulliConfig)
				if err != nil {
					log.Println("Cannot set new config. Tautulli server " + strconv.Itoa(i) + ": " + err.Error() + ".")
					clientError = "Re-enter the API key for Tautulli server '" + config_payload.TautulliConfig[i].TautulliName + "': " + err.Error() + "."
					return err
				}
				config_payload.TautulliConfig[i].TautulliApiKey = apiKey
			}
			config.TautulliConfig = config_payload.TautulliConfig
		case "wrapperr_customize":
			config.WrapperrCustomize = config_payload.WrapperrCustomize
			// An emptied page-text field goes back to its default now
			// instead of staying blank until the next restart.
			defaults, err := files.DefaultCustomize()
			if err != nil {
				log.Println("Cannot set new config. Failed to read the default config: " + err.Error())
				return err
			}
			config.WrapperrCustomize.FillEmptyPageText(defaults)
		case "wrapperr_data":
			config.UseCache = config_payload.WrapperrData.UseCache
			config.UseLogs = config_payload.WrapperrData.UseLogs
			config.PlexAuth = config_payload.WrapperrData.PlexAuth
			config.BasicAuth = config_payload.WrapperrData.BasicAuth
			config.WrapperrRoot = config_payload.WrapperrData.WrapperrRoot
			config.CreateShareLinks = config_payload.WrapperrData.CreateShareLinks
			config.Timezone = config_payload.WrapperrData.Timezone
			config.ApplicationName = config_payload.WrapperrData.ApplicationName
			config.ApplicationURL = config_payload.WrapperrData.ApplicationURL
			config.WrappedEnd = config_payload.WrapperrData.WrappedEnd
			config.WrappedStart = config_payload.WrapperrData.WrappedStart
			config.WrappedDynamic = config_payload.WrapperrData.WrappedDynamic
			config.WrappedDynamicDays = config_payload.WrapperrData.WrappedDynamicDays
			config.WinterTheme = config_payload.WrapperrData.WinterTheme
			config.TrustedProxies = config_payload.WrapperrData.TrustedProxies
		default:
			log.Println("Cannot set new config. Invalid data type received. Type: " + utilities.SanitizeLogValue(config_payload.DataType))
			clientError = "Failed to save new Wrapperr configuration."
			return errors.New("invalid data type")
		}
		return nil
	})
	if clientError != "" {
		context.JSON(http.StatusBadRequest, gin.H{"error": clientError})
		context.Abort()
		return
	} else if err != nil {
		log.Println("Failed to save new Wrapperr configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save new Wrapperr configuration."})
		context.Abort()
		return
	}

	// Applies to the next requests. time.Local is not changed: assigning it
	// while other requests read the clock is a data race.
	if new_time != nil {
		utilities.SetLocation(new_time)
	}

	if config_payload.ClearCache {
		log.Println("Clear cache setting set to true. Clearing cache.")

		err = files.ClearCache()
		if err != nil {
			log.Println("Failed to clear cache. Error: " + err.Error())
		}
	}

	if config_payload.ClearPosterCache {
		log.Println("Clear poster cache setting set to true. Clearing poster cache.")

		err = files.ClearPosterCache()
		if err != nil {
			log.Println("Failed to clear poster cache. Error: " + err.Error())
		}
	}

	log.Println("New Wrapperr configuration saved for type: " + utilities.SanitizeLogValue(config_payload.DataType) + ".")
	context.JSON(http.StatusOK, gin.H{"message": "Saved new Wrapperr config."})

	if config.WrapperrRoot != originalRoot {
		log.Println("Root changed, attempting Wrapperr restart.")
		err = utilities.RestartSelf()
		if err != nil {
			log.Println("Failed to restart. Error: " + err.Error())
		}
	}

	return
}

// API route used to update admin accounts details (username, password).
func ApiUpdateAdmin(context *gin.Context) {
	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		context.Abort()
		return
	}

	// Read payload from Post input
	var admin_payload models.AdminConfigUpdateRequest
	if err := context.ShouldBindJSON(&admin_payload); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	// Test old password
	passwordValidity := utilities.ComparePasswords(adminConfig.AdminPassword, admin_payload.AdminPasswordOriginal)
	if !passwordValidity {
		ipString := utilities.GetOriginIPString(context)
		log.Println("Admin login update failed. Incorrect password." + ipString)
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials."})
		context.Abort()
		return
	}

	// Confirm username length
	if len(admin_payload.AdminUsername) < 4 {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Admin username is too short. Four characters or more required."})
		context.Abort()
		return
	}

	// Confirm password length
	if len(admin_payload.AdminPassword) < 8 {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Admin password is too short. Eight characters or more required."})
		context.Abort()
		return
	}

	// Hash new password
	hash, err := utilities.HashAndSalt(admin_payload.AdminPassword)
	if err != nil {
		log.Println("Failed to hash your password. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash your password."})
		context.Abort()
		return
	}

	// Save the new username and password.
	err = files.UpdateAdminConfig(func(current *models.AdminConfig) error {
		current.AdminUsername = admin_payload.AdminUsername
		current.AdminPassword = hash
		// End every admin session. Plex users stay signed in.
		current.SessionEpoch++
		return nil
	})
	if err != nil {
		log.Println("Failed to update admin. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update admin."})
		context.Abort()
		return
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Admin account updated. All admin sessions ended." + ipString)

	context.JSON(http.StatusOK, gin.H{"message": "Admin account updated."})
	return
}

// API route which validates an admin JWT token
func ApiValidateAdmin(context *gin.Context) {
	middlewares.RefreshSessionCookie(context, middlewares.AdminSession)
	log.Println("Admin login session JWT validated.")
	context.JSON(http.StatusOK, gin.H{"message": "Admin session is valid."})
}

// API route which retrieves lines from the log file
func ApiGetLog(context *gin.Context) {
	logLines, err := files.GetLogLines()
	if err != nil {
		log.Println("Error trying to retrieve log lines. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Error trying to retrieve log lines."})
		context.Abort()
		return
	}

	log.Println("Log lines retrieved for admin.")
	context.JSON(http.StatusOK, gin.H{"message": "Log lines retrieved", "data": logLines, "limit": files.GetMaxLogLinesReturned()})
	return
}

// API route to get all timezones
func ApiGetTimezones(context *gin.Context) {
	timezones, err := files.GetTimezones()
	if err != nil {
		log.Println("Error trying to get timezones. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get timezones."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Timezones received.", "error": false, "data": timezones.Timezones})
	return
}

func ApiWrapperCacheStatistics(context *gin.Context) {
	log.Println("New caching request.")

	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	config, err := files.GetConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr configuration."})
		context.Abort()
		return
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		context.Abort()
		return
	}

	if !config.UseCache {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Caching is not enabled, so a cache request is useless."})
		context.Abort()
		return
	}

	// Check connection to every Tautulli server
	for i := 0; i < len(config.TautulliConfig); i++ {
		log.Println("Checking Tautulli server '" + config.TautulliConfig[i].TautulliName + "'.")
		tautulli_state, err := modules.TautulliTestConnection(config.TautulliConfig[i].TautulliPort, config.TautulliConfig[i].TautulliIP, config.TautulliConfig[i].TautulliHttps, config.TautulliConfig[i].TautulliRoot, config.TautulliConfig[i].TautulliApiKey)
		if err != nil {
			log.Println("Failed to reach Tautulli server '" + config.TautulliConfig[i].TautulliName + "'. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reach Tautulli server '" + config.TautulliConfig[i].TautulliName + "'."})
			context.Abort()
			return
		} else if !tautulli_state {
			log.Println("Failed to ping Tautulli server '" + config.TautulliConfig[i].TautulliName + "' before retrieving statistics.")
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reach Tautulli server '" + config.TautulliConfig[i].TautulliName + "'."})
			context.Abort()
			return
		}
	}

	var userName string = "Caching mode"
	var userId int = 0
	var userEmail string = "N/A"
	var userFriendlyName = "Caching mode"

	// Read payload from Post input
	var cachingRequest models.CacheWrapperrRequest
	if err := context.ShouldBindJSON(&cachingRequest); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	if cachingRequest.CacheLimit < 1 {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Chache limit too low."})
		context.Abort()
		return
	}

	_, cachingComplete, err := modules.GetWrapperStatistics(userName, userFriendlyName, userId, userEmail, config, adminConfig, true, cachingRequest.CacheLimit)
	if err != nil {
		log.Println("Failed to get statistics. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Completed caching request.", "error": false, "data": *cachingComplete})
	return
}

func ApiGetUsers(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	users, err := files.GetUsers()
	if err != nil {
		log.Println("Failed to get users. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Users recieved.", "data": users})
	return
}

func ApiGetUser(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	var userId = context.Param("userId")

	userIDInt, err := strconv.Atoi(userId)
	if err != nil {
		log.Println("Failed to parse user ID. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse user ID."})
		context.Abort()
		return
	}

	user, err := modules.UsersGetUser(userIDInt)
	if errors.Is(err, modules.ErrUserNotFound) {
		context.JSON(http.StatusNotFound, gin.H{"error": "User not found."})
		context.Abort()
		return
	} else if err != nil {
		log.Println("Failed to get user. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Users recieved.", "data": user})
	return
}

func ApiGetUserStatistics(context *gin.Context) {
	log.Println("Admin requesting user statistics.")

	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	config, err := files.GetConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr configuration."})
		context.Abort()
		return
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		context.Abort()
		return
	}

	// Check connection to every Tautulli server
	err = modules.TautulliTestEveryServer()
	if err != nil {
		log.Println("Failed to test Tautulli server. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to test Tautulli server."})
		context.Abort()
		return
	}

	// Sync users from Tautulli to Wrapperr
	err = modules.TautulliSyncUsersToWrapperr()
	if err != nil {
		log.Println("Failed to sync users from Tautulli. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync users from Tautulli."})
		context.Abort()
		return
	}

	var userId = context.Param("userId")

	userIDInt, err := strconv.Atoi(userId)
	if err != nil {
		log.Println("Failed to parse user ID. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse user ID."})
		context.Abort()
		return
	}

	user, err := modules.UsersGetUser(userIDInt)
	if errors.Is(err, modules.ErrUserNotFound) {
		context.JSON(http.StatusNotFound, gin.H{"error": "User not found."})
		context.Abort()
		return
	} else if err != nil {
		log.Println("Failed to get user. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user."})
		context.Abort()
		return
	}

	if !user.Active {
		context.JSON(http.StatusBadRequest, gin.H{"error": "User is not active."})
		context.Abort()
		return
	}

	wrapperrReply, _, err := modules.GetWrapperStatistics(user.User, user.FriendlyName, user.UserID, user.Email, config, adminConfig, false, 0)
	if err != nil {
		log.Println("Failed to get statistics. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics."})
		context.Abort()
		return
	}

	// Queue the posters this page shows, as the user's own statistics page does,
	// so the download endpoint also accepts them.
	if config.WrapperrCustomize.EnablePosters {
		posterRefs := files.ExtractUserPosterReferences(wrapperrReply)
		posterRefs = append(posterRefs, files.ExtractYearPosterReferences(wrapperrReply)...)
		files.EnqueuePosters(posterRefs, config.TautulliConfig, config.WrapperrCustomize.PosterCacheMaxAgeDays)
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Admin retrieved statistics for user: " + user.User + " (" + strconv.Itoa(user.UserID) + ")." + ipString)

	context.JSON(http.StatusOK, wrapperrReply)
	return
}

func ApiSyncTautulliUsers(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	err = modules.TautulliTestEveryServer()
	if err != nil {
		log.Println("Failed to test Tautulli server. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to test Tautulli server."})
		context.Abort()
		return
	}

	err = modules.TautulliSyncUsersToWrapperr()
	if err != nil {
		log.Println("Failed to sync users from Tautulli. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync users from Tautulli."})
		context.Abort()
		return
	}

	newusers, err := files.GetUsers()
	if err != nil {
		log.Println("Failed to new users. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to new users."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Users synced.", "data": newusers})
	return
}

func ApiIgnoreUser(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !configBool {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Wrapperr is not configured."})
		context.Abort()
		return
	}

	var userId = context.Param("userId")

	userIDInt, err := strconv.Atoi(userId)
	if err != nil {
		log.Println("Failed to parse user ID. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse user ID."})
		context.Abort()
		return
	}

	// Read payload from Post input
	var ignorePayload models.AdminIgnoreUser
	if err := context.ShouldBindJSON(&ignorePayload); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	err = modules.UsersSetIgnore(userIDInt, ignorePayload.Ignore)
	if errors.Is(err, modules.ErrUserNotFound) {
		context.JSON(http.StatusNotFound, gin.H{"error": "User not found."})
		context.Abort()
		return
	} else if err != nil {
		log.Println("Failed to update user. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user."})
		context.Abort()
		return
	}

	// Statistics requests still running loaded the cache before this, and
	// their saves are dropped (see files.ClearCache), so the ignored user's
	// plays are not written back.

	err = files.ClearCache()
	if err != nil {
		log.Println("Failed to clear cache. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cache."})
		context.Abort()
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "User toggeled."})
	return
}

// ApiCleanPosterCache manually cleans expired posters
func ApiCleanPosterCache(context *gin.Context) {
	config, err := files.GetConfig()
	if err != nil {
		log.Println("Failed to load config. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load config"})
		return
	}

	maxAge := config.WrapperrCustomize.PosterCacheMaxAgeDays
	err = files.CleanExpiredPosters(maxAge)
	if err != nil {
		log.Println("Failed to clean poster cache. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clean poster cache"})
		return
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Poster cache cleaned." + ipString)
	context.JSON(http.StatusOK, gin.H{"message": "Poster cache cleaned successfully"})
}

// ApiEnrollMFA starts admin MFA enrollment. It generates a new TOTP secret and a QR
// code for the admin's authenticator app. The secret is NOT persisted here - the
// admin must confirm it via ApiActivateMFA. Rejected if MFA is already active.
func ApiEnrollMFA(context *gin.Context) {
	_, mfaActive, err := files.GetAdminState()
	if err != nil {
		log.Println("Failed to load admin state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load admin state."})
		return
	}

	if mfaActive {
		context.JSON(http.StatusBadRequest, gin.H{"error": "MFA is already enabled. Disable it first to re-enroll."})
		return
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		return
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Wrapperr",
		AccountName: adminConfig.AdminUsername,
	})
	if err != nil {
		log.Println("Failed to generate MFA secret. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate MFA secret."})
		return
	}

	// Render the otpauth URL as a QR code PNG and base64-encode it for inline display.
	image, err := key.Image(200, 200)
	if err != nil {
		log.Println("Failed to render MFA QR code. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to render MFA QR code."})
		return
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image); err != nil {
		log.Println("Failed to encode MFA QR code. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encode MFA QR code."})
		return
	}

	reply := models.AdminMFAEnrollReply{
		Secret:       key.Secret(),
		OtpauthURL:   key.URL(),
		QRCodeBase64: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buffer.Bytes()),
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Generated new admin MFA enrollment secret." + ipString)
	context.JSON(http.StatusOK, gin.H{"message": "MFA enrollment started.", "error": false, "data": reply})
}

// ApiActivateMFA validates a code against the supplied secret and, on success,
// persists the secret to enable MFA.
func ApiActivateMFA(context *gin.Context) {
	var request models.AdminMFAActivateRequest
	if err := context.ShouldBindJSON(&request); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		return
	}

	if request.Secret == "" {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Missing MFA secret."})
		return
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		return
	}

	// Re-authenticate with the admin password, as for disabling MFA. Without
	// it, a stolen session could enable MFA with its own secret and lock the
	// admin out.
	if !utilities.ComparePasswords(adminConfig.AdminPassword, request.AdminPassword) {
		ipString := utilities.GetOriginIPString(context)
		log.Println("MFA activation failed. Incorrect password." + ipString)
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials."})
		return
	}

	if !totp.Validate(request.AdminMFACode, request.Secret) {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid MFA code. Please try again."})
		return
	}

	errMFAActive := errors.New("MFA is already enabled.")
	epoch := 0
	err = files.UpdateAdminConfig(func(current *models.AdminConfig) error {
		if current.AdminMFASecret != "" {
			return errMFAActive
		}
		current.AdminMFASecret = request.Secret
		current.SessionEpoch++
		epoch = current.SessionEpoch
		return nil
	})
	if errors.Is(err, errMFAActive) {
		context.JSON(http.StatusBadRequest, gin.H{"error": "MFA is already enabled."})
		return
	} else if err != nil {
		log.Println("Failed to save admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save admin configuration."})
		return
	}

	keepAdminSignedIn(context, epoch)

	ipString := utilities.GetOriginIPString(context)
	log.Println("Admin MFA enabled. Other admin sessions ended." + ipString)
	context.JSON(http.StatusOK, gin.H{"message": "MFA enabled.", "error": false})
}

// ApiDisableMFA clears the stored MFA secret after re-authenticating with the
// admin password.
func ApiDisableMFA(context *gin.Context) {
	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
		return
	}

	var request models.AdminMFADisableRequest
	if err := context.ShouldBindJSON(&request); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		return
	}

	// Re-authenticate with the admin password before disabling MFA.
	if !utilities.ComparePasswords(adminConfig.AdminPassword, request.AdminPassword) {
		ipString := utilities.GetOriginIPString(context)
		log.Println("MFA disable failed. Incorrect password." + ipString)
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials."})
		return
	}

	epoch := 0
	err = files.UpdateAdminConfig(func(current *models.AdminConfig) error {
		current.AdminMFASecret = ""
		current.SessionEpoch++
		epoch = current.SessionEpoch
		return nil
	})
	if err != nil {
		log.Println("Failed to save admin configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save admin configuration."})
		return
	}

	keepAdminSignedIn(context, epoch)

	ipString := utilities.GetOriginIPString(context)
	log.Println("Admin MFA disabled. Other admin sessions ended." + ipString)
	context.JSON(http.StatusOK, gin.H{"message": "MFA disabled.", "error": false})
}

// keepAdminSignedIn gives the admin who just changed MFA a session under the
// new epoch, so only their other sessions end. API clients using a Bearer
// token have to log in again.
func keepAdminSignedIn(context *gin.Context, epoch int) {
	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		log.Println("Failed to load admin configuration for a new session. Error: " + err.Error())
		return
	}
	token, err := modules.CreateAdminToken(adminConfig.AdminUsername, epoch)
	if err != nil {
		log.Println("Failed to create a new admin session. Error: " + err.Error())
		return
	}
	middlewares.SetSessionCookie(context, middlewares.AdminSession, token)
}
