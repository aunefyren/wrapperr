package utilities

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"github.com/aunefyren/wrapperr/models"

	"github.com/gin-gonic/gin"
	"github.com/kardianos/osext"
	"golang.org/x/crypto/bcrypt"
)

func decodeBase64BigInt(s string) *big.Int {
	buffer, err := base64.URLEncoding.WithPadding(base64.NoPadding).DecodeString(s)
	if err != nil {
		log.Fatalf("failed to decode base64: %v", err)
	}

	return big.NewInt(0).SetBytes(buffer)
}

func checkScopes(requiredScopes []string, providedScopes string) bool {

	for _, value := range requiredScopes {
		if !strings.Contains(providedScopes, value) {
			return false
		}
	}

	return true
}

// passwordHashCost is the bcrypt cost for admin passwords. It used to be
// bcrypt.MinCost (4), which makes a leaked admin.json cheap to crack.
const passwordHashCost = bcrypt.DefaultCost

// HashAndSalt hashes a password with bcrypt.
func HashAndSalt(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordHashCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// PasswordNeedsRehash reports whether a stored hash uses a lower cost than
// HashAndSalt does now, so it should be replaced after the next login.
func PasswordNeedsRehash(hash string) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	return err == nil && cost < passwordHashCost
}

func ComparePasswords(hashedPwd string, pwd string) bool {
	// Since we'll be getting the hashed password from the DB it
	// will be a string so we'll need to convert it to a byte slice
	plainPwd := []byte(pwd)

	byteHash := []byte(hashedPwd)
	err := bcrypt.CompareHashAndPassword(byteHash, plainPwd)
	if err != nil {
		return false
	}

	return true
}

func RestartSelf() error {
	self, err := osext.Executable()
	if err != nil {
		return err
	}
	args := os.Args
	env := os.Environ()
	// Windows does not support exec syscall.
	if runtime.GOOS == "windows" {
		cmd := exec.Command(self, args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		cmd.Env = env
		err := cmd.Run()
		if err == nil {
			os.Exit(0)
		}
		return err
	}
	return syscall.Exec(self, args, env)
}

func GetOriginIPString(context *gin.Context) (stringReply string) {
	ip := context.ClientIP()
	stringReply = " - Origin: " + string(ip) + " "
	return
}

// maxLogValueLength is the number of characters SanitizeLogValue keeps.
const maxLogValueLength = 200

// SanitizeLogValue makes an untrusted value safe to write into a log line.
// Control, format and line/paragraph separator characters (including CR and LF)
// are replaced with '?', so the value cannot start a forged log record, and the
// result is capped at maxLogValueLength characters.
func SanitizeLogValue(value string) string {
	var builder strings.Builder
	count := 0

	for _, r := range strings.ToValidUTF8(value, "?") {
		if count == maxLogValueLength {
			builder.WriteString("...")
			break
		}

		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			r = '?'
		}

		builder.WriteRune(r)
		count++
	}

	return builder.String()
}

func BuildURL(port int, domain_ip string, https bool, url_base string) (string, error) {

	host := strings.TrimSpace(domain_ip)
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimPrefix(host, "https://")
	host = strings.Trim(host, "/")

	// The host must be a bare host name or IP literal. Without this check a value
	// such as "example.com?" or "example.com#" re-points the request at another
	// server, and any credential appended to the query string later would be sent
	// along to it.
	if host == "" || strings.ContainsAny(host, "/?#@\\ \t") {
		return "", errors.New("Invalid host.")
	}

	if port < 1 || port > 65535 {
		return "", errors.New("Invalid port.")
	}

	scheme := "http"
	if https {
		scheme = "https"
	}

	// net.JoinHostPort brackets IPv6 literals for us.
	urlObject := url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(host, strconv.Itoa(port)),
	}

	// Omit the port when it is the default one for the scheme
	if (https && port == 443) || (!https && port == 80) {
		urlObject.Host = host
	}

	if url_base != "" {
		urlObject = *urlObject.JoinPath(strings.Trim(url_base, "/"))
	}

	urlString := urlObject.String() + "/"

	// Re-parse as a final guard against anything that is still malformed
	parsedURL, err := url.Parse(urlString)
	if err != nil || parsedURL.Hostname() == "" || parsedURL.User != nil ||
		parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
		return "", errors.New("Invalid URL.")
	}

	return urlString, nil
}

func PrintASCII() {
	fmt.Println(``)
	fmt.Println(` ___       __    ________   ________   ________   ________   _______    ________   ________     `)
	fmt.Println(`|\  \     |\  \ |\   __  \ |\   __  \ |\   __  \ |\   __  \ |\  ___ \  |\   __  \ |\   __  \    `)
	fmt.Println(`\ \  \    \ \  \\ \  \|\  \\ \  \|\  \\ \  \|\  \\ \  \|\  \\ \   __/| \ \  \|\  \\ \  \|\  \   `)
	fmt.Println(` \ \  \  __\ \  \\ \   _  _\\ \   __  \\ \   ____\\ \   ____\\ \  \_|/__\ \   _  _\\ \   _  _\  `)
	fmt.Println(`  \ \  \|\__\_\  \\ \  \\  \|\ \  \ \  \\ \  \___| \ \  \___| \ \  \_|\ \\ \  \\  \|\ \  \\  \| `)
	fmt.Println(`   \ \____________\\ \__\\ _\ \ \__\ \__\\ \__\     \ \__\     \ \_______\\ \__\\ _\ \ \__\\ _\ `)
	fmt.Println(`    \|____________| \|__|\|__| \|__|\|__| \|__|      \|__|      \|_______| \|__|\|__| \|__|\|__|`)
	fmt.Println(` ____________   ____________   ____________   ____________   ____________   ____________   ____________  `)
	fmt.Println(`|\____________\|\____________\|\____________\|\____________\|\____________\|\____________\|\____________\`)
	fmt.Println(`\|____________|\|____________|\|____________|\|____________|\|____________|\|____________|\|____________|`)
	fmt.Println(``)
}

// AuthFailedKey marks a request whose credentials were checked and rejected.
// The login rate limit counts such a request even though the reply carries a
// Basic challenge (a bare challenge, sent before any credentials, is not
// counted).
const AuthFailedKey = "wrapperr_auth_failed"

// challengeBasicAuth answers 401 with a Basic challenge, so the browser shows
// its login prompt. It is only sent from the admin login route, so browsers
// keep the credentials for /api/login/ and not for the rest of the API.
func challengeBasicAuth(context *gin.Context, message string) {
	context.Writer.Header().Set("WWW-Authenticate", `Basic realm="Wrapperr admin", charset="UTF-8"`)
	context.JSON(http.StatusUnauthorized, gin.H{"error": message})
	context.Abort()
}

// ValidateBasicAuth checks the HTTP Basic credentials of an admin login. On
// failure it has already answered with a challenge: a missing header asks the
// browser for credentials, and wrong ones ask again instead of leaving the
// browser stuck with the saved, wrong ones.
func ValidateBasicAuth(context *gin.Context, adminConfig models.AdminConfig) (err error) {
	username, password, okay := context.Request.BasicAuth()
	if !okay {
		challengeBasicAuth(context, "No basic auth present.")
		return errors.New("No basic auth present.")
	}

	passwordValidity := ComparePasswords(adminConfig.AdminPassword, password)
	if !passwordValidity || adminConfig.AdminUsername != username {
		context.Set(AuthFailedKey, true)
		challengeBasicAuth(context, "Login failed. Username or password is incorrect.")
		return errors.New("Invalid username or password.")
	}

	return nil
}
