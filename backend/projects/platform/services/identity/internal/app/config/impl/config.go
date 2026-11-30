package impl

import (
	"encoding/base64"
	"errors"
	"net/url"
	"net"
	"os"
	"strings"

	"github.com/google/uuid"

	"grovehub/services/identity/internal/app/config"
)

func Load() (config.Config, error) {
	settings := config.Config{
		AdminIDs: make(map[string]bool),
		SetupURL: os.Getenv("IDENTITY_SETUP_URL"),
		ResetURL: os.Getenv("IDENTITY_RESET_URL"),
		AllowedOrigin: os.Getenv("IDENTITY_ALLOWED_ORIGIN"),
	}

	// RBAC is mandatory in every environment. Reject obsolete bypass settings.
	if mode := os.Getenv("IDENTITY_RBAC_MODE"); mode != "" && mode != "strict" {
		return config.Config{}, errors.New("Identity requires strict RBAC")
	}

	for _, entry := range strings.Split(os.Getenv("IDENTITY_ADMIN_ACCOUNT_IDS"), ",") {
		accountID, err := uuid.Parse(strings.TrimSpace(entry))
		if err == nil {
			settings.AdminIDs[accountID.String()] = true
		}
	}

	key, err := base64.StdEncoding.DecodeString(os.Getenv("IDENTITY_INVITATION_KEY_B64"))
	if err == nil && len(key) == 32 {
		settings.EncryptionKey = key
	}

	if settings.AllowedOrigin != "" {
		origin, err := url.Parse(settings.AllowedOrigin)
		if err != nil || !trustedOriginScheme(origin) || origin.Host == "" ||
			origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" ||
			origin.User != nil {
			return config.Config{}, errors.New("identity allowed origin must be HTTPS, or HTTP on loopback")
		}
	}

	return settings, nil
}

// Local Vite development may use HTTP only on a genuine loopback host.
// Public hosts must always use HTTPS.
func trustedOriginScheme(origin *url.URL) bool {
	if origin.Scheme == "https" {
		return true
	}
	if origin.Scheme != "http" {
		return false
	}
	host := origin.Hostname()
	if host == "localhost" {
		return true
	}
	address := net.ParseIP(host)
	return address != nil && address.IsLoopback()
}
