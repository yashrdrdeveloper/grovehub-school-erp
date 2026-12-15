// Package gateway exposes application-neutral route tiers and workload verification.
package gateway

import (
	"net/http"

	"grovehub/libs/core/gateway/internal/src/config"
	"grovehub/libs/core/gateway/internal/src/contracts"
	"grovehub/libs/core/gateway/internal/src/operations/credential"
	"grovehub/libs/core/gateway/internal/src/operations/restricted"
	"grovehub/libs/core/gateway/internal/src/operations/transport"
	"grovehub/libs/core/gateway/internal/src/operations/workload"
)

type Tier = contracts.Tier

const (
	Public     = contracts.Public
	Protected  = contracts.Protected
	Restricted = contracts.Restricted
)

type WorkloadVerifier = contracts.WorkloadVerifier
type WorkloadClaims = contracts.WorkloadClaims
type CredentialVerifier = contracts.CredentialVerifier
type RoutePolicy = contracts.RoutePolicy
type TrustedWorkloadKey = contracts.TrustedWorkloadKey
type WorkloadKeyConfig = contracts.WorkloadKeyConfig
type Ed25519Credentials = credential.Ed25519Credentials
type ScopedWorkloadVerifier = workload.ScopedWorkloadVerifier
type WorkloadTransport = transport.WorkloadTransport

var ErrWorkloadDenied = contracts.ErrWorkloadDenied

var NewEd25519Credentials = config.NewEd25519Credentials
var SignWorkload = credential.SignWorkload
var RestrictedOnly = restricted.RestrictedOnly
var NewWorkloadHTTPClient = transport.NewWorkloadHTTPClient
var NewRemoteHandler = transport.NewRemoteHandler
var WorkloadFrom = workload.WorkloadFrom

var (
	_ WorkloadVerifier   = ScopedWorkloadVerifier{}
	_ CredentialVerifier = Ed25519Credentials{}
	_ http.RoundTripper  = (*WorkloadTransport)(nil)
)
