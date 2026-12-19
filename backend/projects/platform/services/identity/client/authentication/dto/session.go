// Package dto defines authentication session contracts shared with trusted
// project gateways.
package dto

import (
	"grovehub/libs/core/request"
	"time"
)

type ResolveResponse struct {
	ProjectID         string    `json:"projectId"`
	AccountID         string    `json:"accountId"`
	PersonGID         string    `json:"personGid"`
	TenantID          string    `json:"tenantId"`
	SessionID         string    `json:"sessionId"`
	SessionGeneration int64     `json:"sessionGeneration"`
	Admin             bool      `json:"admin"`
	AuthenticatedAt   time.Time `json:"authenticatedAt"`
}

type Login struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
	ProjectID  string `json:"-"`
	TenantID   string `json:"-"`
}

type LoginRequest struct {
	request.Request
	RequestBody Login
}

type LoginData struct {
	AccountID     string `json:"accountId"`
	PersonGID     string `json:"personGid"`
	SessionID     string `json:"sessionId"`
	ExpiresIn     int    `json:"expiresIn"`
	RequiresSetup bool   `json:"requiresSetup"`
}

// LoginGrant is passed only between trusted project services over a restricted
// Integration route; School/Internal Tool controllers must set cookies and
// must never serialize the credential fields to browser responses.
type LoginGrant struct {
	Data         LoginData `json:"data"`
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	CSRFToken    string    `json:"csrfToken"`
}
