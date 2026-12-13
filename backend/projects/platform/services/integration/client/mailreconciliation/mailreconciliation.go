// Package mailreconciliation exposes the authenticated HTTP diagnostic contract.
package mailreconciliation

import (
	internal "grovehub/services/integration/internal/app/client/mailreconciliation"
	implementation "grovehub/services/integration/internal/app/client/mailreconciliation/impl"
	dto "grovehub/services/integration/internal/app/dto/mail"
)

type SearchRequest = dto.SearchHTTPRequest
type Report = dto.Report

type Client = internal.Client

var New = implementation.New
