package routes

import (
	"crypto/subtle"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/middlewares"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"
	"github.com/aunefyren/wrapperr/utilities"
	"github.com/pquerna/otp/totp"

	"github.com/gin-gonic/gin"
)

// validThumbPath restricts poster thumb paths to Tautulli's metadata image form,
// preventing the download endpoint from being used to proxy arbitrary URLs.
var validThumbPath = regexp.MustCompile(`^/library/metadata/\d+/thumb(/\d+)?$`)

// validServerHash and validPosterFilename are strict allowlists for the poster
// serve route. They constrain the user-provided path segments to characters that
// cannot express a directory traversal (no "/", "\", "." beyond the extension),
// closing the path-injection surface before the values reach the filesystem.
var validServerHash = regexp.MustCompile(`^[a-f0-9]{16}$`)
var validPosterFilename = regexp.MustCompile(`^[0-9]+\.jpg$`)

// validLinkUserID and validLinkUUID constrain the share link file name taken
// from the (unauthenticated) share link request. Links are saved as either a
// user ID or a UUID, so nothing else should ever reach the filesystem.
var validLinkUserID = regexp.MustCompile(`^[0-9]+$`)
var validLinkUUID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

// API route which retrieves the Wrapperr version and some minor details (application name, Plex-Auth...).
func ApiGetWrapperrVersion(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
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

	versionReply := models.WrapperrVersion{
		WrapperrVersion:              config.WrapperrVersion,
		ApplicationName:              config.ApplicationName,
		PlexAuth:                     config.PlexAuth,
		WrapperrFrontPageTitle:       config.WrapperrCustomize.WrapperrFrontPageTitle,
		WrapperrFrontPageSubtitle:    config.WrapperrCustomize.WrapperrFrontPageSubtitle,
		WrapperrFrontPageSearchTitle: config.WrapperrCustomize.WrapperrFrontPageSearchTitle,
		WrapperrText:                 config.WrapperrCustomize.PageText(),
		ClientKey:                    config.ClientKey,
		WrapperrConfigured:           configBool,
		WinterTheme:                  config.WinterTheme,
		Message:                      "Retrieved Wrapperr version.",
		Error:                        false,
		WrapperrRoot:                 config.WrapperrRoot,
		BasicAuth:                    config.BasicAuth,
		PlexPublicURL:                modules.GetPlexPublicURL(),
		UserSession:                  config.PlexAuth && middlewares.HasValidSession(context, middlewares.UserSession),
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Retrieved Wrapperr version." + ipString)

	context.JSON(http.StatusOK, versionReply)
	return
}

// API route which returns if whether or not a Wrapperr admin is configured.
func ApiGetAdminState(context *gin.Context) {
	admin, mfaBool, err := files.GetAdminState()
	if err != nil {
		log.Println("Failed to load admin state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load admin state."})
		context.Abort()
		return
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Retrieved Wrapperr admin state." + ipString)

	session := admin && middlewares.HasValidSession(context, middlewares.AdminSession)

	context.JSON(http.StatusOK, gin.H{"message": "Retrieved Wrapperr version.", "error": false, "data": admin, "mfa": mfaBool, "session": session})
	return
}

// API route which retrieves the Wrapperr settings needed for the front-end.
func ApiGetFunctions(context *gin.Context) {
	config, err := files.GetConfig()
	if err != nil {
		log.Println("Failed to load Wrapperr configuration. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr configuration."})
		context.Abort()
		return
	}

	functionReply := models.WrapperrFunctions{
		WrapperrVersion:   config.WrapperrVersion,
		PlexAuth:          config.PlexAuth,
		WrapperrCustomize: config.WrapperrCustomize,
		CreateShareLinks:  config.CreateShareLinks,
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Retrieved Wrapperr functions." + ipString)

	context.JSON(http.StatusOK, gin.H{"message": "Functions retrieved.", "data": functionReply})
	return
}

// API route used to create the admin account and claim the Wrapperr server
func ApiCreateAdmin(context *gin.Context) {
	admin, _, err := files.GetAdminState()
	if err != nil {
		log.Println("Failed to load admin state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load admin state."})
		context.Abort()
		return
	}

	if admin {
		log.Println("Admin creation failed. Admin already configured.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Admin already configured."})
		context.Abort()
		return
	} else {
		// Read payload from Post input
		var admin_payload models.AdminConfig
		if err := context.ShouldBindJSON(&admin_payload); err != nil {
			log.Println("Failed to parse request. Error: " + err.Error())
			context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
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
			log.Println("Admin creation failed. Could not hash new password. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash your password."})
			context.Abort()
			return
		}
		// Save new admin config. ClaimAdmin checks again under its lock, so
		// two parallel requests cannot both claim the server.
		err = files.ClaimAdmin(models.AdminConfig{
			AdminUsername: admin_payload.AdminUsername,
			AdminPassword: hash,
		})
		if errors.Is(err, files.ErrAdminAlreadyConfigured) {
			log.Println("Admin creation failed. Admin already configured.")
			context.JSON(http.StatusBadRequest, gin.H{"error": "Admin already configured."})
			context.Abort()
			return
		} else if err != nil {
			log.Println("Admin creation failed. Could not save configuration. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save new admin."})
			context.Abort()
			return
		}

		log.Println("New admin account created. Server is now claimed.")

		context.JSON(http.StatusCreated, gin.H{"message": "Admin created."})
		return
	}
}

// API route which returns if whether or not Wrapperr is configured.
func ApiWrapperrConfigured(context *gin.Context) {
	configBool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else {
		ipString := utilities.GetOriginIPString(context)
		log.Println("Retrieved Wrapperr configuration state." + ipString)

		context.JSON(http.StatusOK, gin.H{"message": "Retrieved Wrapperr configuration state.", "error": false, "data": configBool})
		return
	}
}

// API route which trades admin login credentials for an admin JWT session token. Valid for three days.
func ApiLogInAdmin(context *gin.Context) {
	admin, mfaActive, err := files.GetAdminState()
	if err != nil {
		log.Println("Failed to load admin state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load admin state."})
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
	if !admin {
		log.Println("Admin login failed. Admin is not configured.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Admin login failed. Admin is not configured."})
		context.Abort()
		return
	} else {
		adminConfig, err := files.GetAdminConfig()
		if err != nil {
			log.Println("Failed to load Wrapperr admin configuration. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr admin configuration."})
			context.Abort()
			return
		}

		var username string
		var password string
		var mfaCode string

		if !config.BasicAuth {
			// Read payload from Post input
			var admin_payload models.AdminLoginRequest
			if err := context.ShouldBindJSON(&admin_payload); err != nil {
				log.Println("Failed to parse request. Error: " + err.Error())
				context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
				context.Abort()
				return
			}

			username = admin_payload.AdminUsername
			password = admin_payload.AdminPassword
			mfaCode = admin_payload.AdminMFACode

			// Hash new password
			passwordValidity := utilities.ComparePasswords(adminConfig.AdminPassword, password)

			// Validate admin username and password
			if !passwordValidity || adminConfig.AdminUsername != username {
				ipString := utilities.GetOriginIPString(context)
				log.Println("Admin login failed. Incorrect admin username or password." + ipString)
				context.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed. Username or password is incorrect."})
				context.Abort()
				return
			}

			if mfaActive {
				mfaValid := totp.Validate(mfaCode, adminConfig.AdminMFASecret)
				if !mfaValid {
					ipString := utilities.GetOriginIPString(context)
					log.Println("Admin login failed. Invalid MFA token." + ipString)
					context.JSON(http.StatusUnauthorized, gin.H{"error": "MFA code required or invalid."})
					context.Abort()
					return
				}
			}
		} else {
			// The browser's Basic prompt supplies the username and password.
			// ValidateBasicAuth has written the challenge when they are
			// missing or wrong.
			err = utilities.ValidateBasicAuth(context, adminConfig)
			if err != nil {
				ipString := utilities.GetOriginIPString(context)
				log.Println("Admin Basic login failed. Error: " + err.Error() + ipString)
				return
			}

			// Basic has no field for a one-time code, so with MFA enrolled the
			// login form sends it in the JSON body next to the Basic header.
			if mfaActive {
				var admin_payload models.AdminLoginRequest
				if err := context.ShouldBindJSON(&admin_payload); err != nil && !errors.Is(err, io.EOF) {
					log.Println("Failed to parse request. Error: " + err.Error())
					context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
					context.Abort()
					return
				}
				if !totp.Validate(admin_payload.AdminMFACode, adminConfig.AdminMFASecret) {
					ipString := utilities.GetOriginIPString(context)
					log.Println("Admin Basic login failed. Invalid MFA token." + ipString)
					context.JSON(http.StatusUnauthorized, gin.H{"error": "MFA code required or invalid."})
					context.Abort()
					return
				}
			}
		}

		// The credentials are correct. Upgrade a hash made with the old, low
		// bcrypt cost while the password is at hand.
		if config.BasicAuth {
			_, password, _ = context.Request.BasicAuth()
		}
		upgradePasswordHash(adminConfig.AdminPassword, password)

		token, err := modules.CreateAdminToken(adminConfig.AdminUsername, adminConfig.SessionEpoch)
		if err != nil {
			log.Println("Failed to create JWT token. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create JWT token."})
			context.Abort()
			return
		}

		ipString := utilities.GetOriginIPString(context)
		log.Println("Created and retrieved admin login JWT Token." + ipString)

		middlewares.SetSessionCookie(context, middlewares.AdminSession, token)
		context.JSON(http.StatusOK, gin.H{"message": "Login cookie created.", "error": false})
		return
	}
}

// upgradePasswordHash replaces the stored admin password hash with one made
// at the current bcrypt cost, if it was made at a lower one. The hash is only
// replaced if it has not changed meanwhile. Failure is logged, not fatal: the
// old hash keeps working.
func upgradePasswordHash(storedHash string, password string) {
	if !utilities.PasswordNeedsRehash(storedHash) {
		return
	}
	newHash, err := utilities.HashAndSalt(password)
	if err != nil {
		log.Println("Failed to upgrade the admin password hash. Error: " + err.Error())
		return
	}
	err = files.UpdateAdminConfig(func(current *models.AdminConfig) error {
		if current.AdminPassword == storedHash {
			current.AdminPassword = newHash
		}
		return nil
	})
	if err != nil {
		log.Println("Failed to save the upgraded admin password hash. Error: " + err.Error())
		return
	}
	log.Println("Upgraded the admin password hash to the current bcrypt cost.")
}

// APi route which trades admin login credentials for an admin JWT session token. Valid for three days.
func ApiGetTautulliConncection(context *gin.Context) {
	// Read payload from Post input
	var tautulli_connection models.TautulliConfig
	if err := context.ShouldBindJSON(&tautulli_connection); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	// The admin UI only has the masked API key; use the stored one for the same address.
	if tautulli_connection.TautulliApiKey == tautulliApiKeyPlaceholder {
		config, err := files.GetConfig()
		if err != nil {
			log.Println("Failed to load Wrapperr configuration. Error: " + err.Error())
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Wrapperr configuration."})
			context.Abort()
			return
		}

		apiKey, err := resolveTautulliApiKey(tautulli_connection, config.TautulliConfig)
		if err != nil {
			log.Println("Cannot test Tautulli connection. " + err.Error() + ".")
			context.JSON(http.StatusBadRequest, gin.H{"error": "Re-enter the Tautulli API key: " + err.Error() + "."})
			context.Abort()
			return
		}
		tautulli_connection.TautulliApiKey = apiKey
	}

	if tautulli_connection.TautulliApiKey == "" || tautulli_connection.TautulliIP == "" || tautulli_connection.TautulliPort == 0 {
		log.Println("Cannot test Tautulli connection. Invalid Tautulli connection details received.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Tautulli connection details specified are invalid."})
		context.Abort()
		return
	}

	tautulli_state, err := modules.TautulliTestConnection(tautulli_connection.TautulliPort, tautulli_connection.TautulliIP, tautulli_connection.TautulliHttps, tautulli_connection.TautulliRoot, tautulli_connection.TautulliApiKey)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": redactApiKey(err.Error(), tautulli_connection.TautulliApiKey)})
		context.Abort()
		return
	}

	booleanReply := models.BooleanReply{
		Message: "Tested Tautulli connection.",
		Error:   false,
		Data:    tautulli_state,
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Tested Tautulli connection." + ipString)

	context.JSON(http.StatusOK, booleanReply)
	return
}

// Get shareable link
func ApiGetShareLink(context *gin.Context) {
	config_bool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !config_bool {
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

	if !config.CreateShareLinks {
		log.Println("Shareable links are not enabled in the Wrapperr configuration.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Shareable links are not enabled in the Wrapperr configuration."})
		context.Abort()
		return
	}

	// Read payload from Post input
	var link_payload models.WrapperrShareLinkGetRequest
	if err := context.ShouldBindJSON(&link_payload); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	var fileName string
	var hash string

	hash_array := strings.Split(link_payload.Hash, "-")

	if len(hash_array) < 2 {
		log.Println("Failed to split hash string while looking for user ID.")
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid shared link."})
		context.Abort()
		return
	}

	if config.PlexAuth {
		for j := 1; j < len(hash_array); j++ {
			if j != 1 {
				hash = hash + "-"
			}
			hash = hash + hash_array[j]
		}

		fileName = hash_array[0]
	} else {
		for j := 1; j < len(hash_array); j++ {
			if j != 1 {
				hash = hash + "-"
			}
			hash = hash + hash_array[j]
		}

		fileName = hash
	}

	if config.PlexAuth && !validLinkUserID.MatchString(fileName) {
		log.Println("Share link request contained an invalid user ID.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shared link."})
		context.Abort()
		return
	} else if !config.PlexAuth && !validLinkUUID.MatchString(fileName) {
		log.Println("Share link request contained an invalid hash.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shared link."})
		context.Abort()
		return
	}

	// Every failure gets the same answer: telling "expired" apart from
	// "invalid" before checking the hash would reveal which user IDs have
	// made a link. Nothing is written here, so an anonymous lookup cannot
	// overwrite a link the user is saving at the same moment; housekeeping
	// deletes expired links.
	invalidLink := func(reason string) {
		log.Println("Failed to retrieve Wrapperr share link with hash: " + utilities.SanitizeLogValue(link_payload.Hash) + ". " + reason)
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid shared link."})
		context.Abort()
	}

	share_link_object, err := files.GetLink(fileName)
	if err != nil {
		invalidLink("Error: " + err.Error())
		return
	}

	if subtle.ConstantTimeCompare([]byte(share_link_object.Hash), []byte(hash)) != 1 {
		invalidLink("Wrong hash.")
		return
	}

	expired, err := files.ShareLinkExpired(share_link_object.Date, time.Now())
	if err != nil {
		invalidLink("Failed to parse link date. Error: " + err.Error())
		return
	}

	if expired || share_link_object.Expired {
		log.Println("Share link " + fileName + " has expired.")
		context.JSON(http.StatusBadRequest, gin.H{"error": "This shared link has expired."})
		context.Abort()
		return
	}

	{
		share_link_object.Message = "Shared link retrieved."
		share_link_object.Error = false
		applyShareLinkFunctions(share_link_object, config)
		// Older links stored year top lists that still carried the
		// first viewer's identity; serve them without it.
		modules.ScrubYearLists(&share_link_object.Content.Data)

		ipString := utilities.GetOriginIPString(context)
		log.Println("Retrieved Wrapperr share link made by User ID/with hash: " + fileName + "." + ipString)

		// Queue the link's posters, as the statistics page does, so they are
		// fetched again once they are no longer cached. Registering them lets
		// the viewer's own retry (POST /download/poster) through as well,
		// without a session even with Plex Auth.
		if config.WrapperrCustomize.EnablePosters {
			files.RegisterSharedPosterReferences(share_link_object.Content.Data)
			files.EnqueueSharedPosters(share_link_object.Content.Data, config.TautulliConfig, config.WrapperrCustomize.PosterCacheMaxAgeDays)
		}

		context.JSON(http.StatusCreated, share_link_object)
	}
}

func ApiLoginPlexAuth(context *gin.Context) {
	config_bool, err := files.GetConfigState()
	if err != nil {
		log.Println("Failed to retrieve configuration state. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve configuration state."})
		context.Abort()
		return
	} else if !config_bool {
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

	// Read payload from Post input
	var payload models.LoginPlexAuth
	if err := context.ShouldBindJSON(&payload); err != nil {
		log.Println("Failed to parse request. Error: " + err.Error())
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		context.Abort()
		return
	}

	// Confirm username length
	if payload.ID == 0 || payload.Code == "" {
		log.Println("Cannot retrieve Plex Auth login state. Invalid ID or Code received.")
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Login ID and/or Code is invalid."})
		context.Abort()
		return
	}

	plex_auth, err := modules.GetPlexAuthLogin(payload.ID, payload.Code, config.WrapperrVersion, config.ClientKey)
	if err != nil {
		log.Println("Failed to retrieve Plex Auth pin. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve Plex Auth pin."})
		context.Abort()
		return
	}

	if plex_auth.AuthToken == "" {
		log.Println("Plex Auth response invalid. No Authtoken received.")
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Plex Auth response invalid."})
		context.Abort()
		return
	}

	token, err := modules.CreateToken("Plex Auth", false, plex_auth.AuthToken)
	if err != nil {
		log.Println("Failed to create JWT token. Error: " + err.Error())
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create JWT token."})
		context.Abort()
		return
	}

	ipString := utilities.GetOriginIPString(context)
	log.Println("Created and retrieved Plex Auth login JWT Token." + ipString)

	middlewares.SetSessionCookie(context, middlewares.UserSession, token)
	context.JSON(http.StatusCreated, gin.H{"message": "Login cookie created", "error": false})
	return
}

// ApiLogout removes a session cookie. The body names the session to end:
// {"session": "admin"} or {"session": "user"}. Logging out of a valid admin
// session also ends the admin's sessions on every other device, so a copy of
// the cookie stops working. A user JWT stays valid until it expires; only
// the browser forgets it.
func ApiLogout(context *gin.Context) {
	var request struct {
		Session string `json:"session"`
	}
	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse request."})
		return
	}
	kind, ok := middlewares.ParseSessionKind(request.Session)
	if !ok {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Unknown session."})
		return
	}
	// Only a valid admin session may end the admin sessions; otherwise anyone
	// could log the admin out.
	if kind == middlewares.AdminSession && middlewares.HasValidSession(context, middlewares.AdminSession) {
		if _, err := files.EndAdminSessions(); err != nil {
			log.Println("Failed to end admin sessions. Error: " + err.Error())
		} else {
			log.Println("Admin logged out. All admin sessions ended." + utilities.GetOriginIPString(context))
		}
	}
	middlewares.ClearSessionCookie(context, kind)
	context.JSON(http.StatusOK, gin.H{"message": "Logged out.", "error": false})
}

// ApiGetPoster serves cached poster images
func ApiGetPoster(context *gin.Context) {
	serverHash := context.Param("serverHash")
	filename := context.Param("filename")

	// Strictly validate inputs against an allowlist before they are used to build a
	// filesystem path. The character classes forbid path separators and traversal
	// sequences, so the values cannot escape the posters directory.
	if !validServerHash.MatchString(serverHash) || !validPosterFilename.MatchString(filename) {
		ipString := utilities.GetOriginIPString(context)
		log.Printf("[Posters] Blocked invalid poster request: hash=%q file=%q %s", utilities.SanitizeLogValue(serverHash), utilities.SanitizeLogValue(filename), ipString)
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poster request"})
		return
	}

	// Get poster path with security validation
	posterPath, err := files.GetPosterPath(serverHash, filename)
	if err != nil {
		ipString := utilities.GetOriginIPString(context)
		log.Printf("[Posters] Blocked invalid path request: %s %s", err.Error(), ipString)
		context.JSON(http.StatusForbidden, gin.H{"error": "Invalid path"})
		return
	}

	// Check if file exists
	if _, err := os.Stat(posterPath); os.IsNotExist(err) {
		context.JSON(http.StatusNotFound, gin.H{"error": "Poster not found"})
		return
	}

	// Let browsers cache served posters to avoid repeated requests for the same art.
	context.Header("Cache-Control", "public, max-age=86400")

	// Serve the file
	context.File(posterPath)
}

// ApiDownloadPoster handles on-demand poster downloads (lazy loading)
func ApiDownloadPoster(context *gin.Context) {
	type PosterRequest struct {
		ServerHash string `json:"server_hash"`
		RatingKey  int    `json:"rating_key"`
		ThumbPath  string `json:"thumb_path"`
	}

	var request PosterRequest
	if err := context.BindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Load config
	config, err := files.GetConfig()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load config"})
		return
	}

	// Check if posters are enabled
	if !config.WrapperrCustomize.EnablePosters {
		context.JSON(http.StatusForbidden, gin.H{"error": "Posters are disabled"})
		return
	}

	// Validate the thumb path so this endpoint cannot be used to make Wrapperr
	// request arbitrary URLs from Tautulli using its API key (SSRF protection).
	if !validThumbPath.MatchString(request.ThumbPath) {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thumb path"})
		return
	}

	posterRef := files.PosterReference{
		ServerHash: request.ServerHash,
		RatingKey:  request.RatingKey,
		ThumbPath:  request.ThumbPath,
	}

	// With Plex Auth, only a signed-in Plex user may make Wrapperr download
	// from Tautulli, as for the statistics. An admin session is not a user
	// session. The posters of a share link are the exception: viewing the
	// link queues them anyway (ApiGetShareLink), and its viewers usually
	// have no session.
	if config.PlexAuth && !files.IsSharedPosterReference(posterRef) && !middlewares.HasValidSession(context, middlewares.UserSession) {
		ipString := utilities.GetOriginIPString(context)
		log.Println("Refused poster download without a Plex user session." + ipString)
		context.JSON(http.StatusUnauthorized, gin.H{"error": "Failed to authorize request."})
		return
	}

	// Find matching Tautulli config
	var matchedConfig *models.TautulliConfig
	for _, tautulliConfig := range config.TautulliConfig {
		if files.GetTautulliServerHash(tautulliConfig) == request.ServerHash {
			matchedConfig = &tautulliConfig
			break
		}
	}

	if matchedConfig == nil {
		context.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
		return
	}

	// Only fetch posters the server listed on a statistics or share link page, so
	// anonymous callers cannot make Wrapperr download and store arbitrary images.
	if !files.IsKnownPosterReference(posterRef) {
		context.JSON(http.StatusNotFound, gin.H{"error": "Poster not found"})
		return
	}

	// Queue the download through the bounded background worker pool (deduplicated,
	// concurrency-limited) rather than spawning an unbounded goroutine per request.
	files.EnqueuePoster(*matchedConfig, posterRef, config.WrapperrCustomize.PosterCacheMaxAgeDays)

	// Return success immediately (download happens in background)
	context.JSON(http.StatusAccepted, gin.H{"message": "Poster download queued"})
}
