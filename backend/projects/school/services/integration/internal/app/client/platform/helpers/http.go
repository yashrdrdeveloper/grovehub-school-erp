// Package helpers contains shared Platform HTTP response and metadata handling.
package helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	headercontext "grovehub/libs/core/headercontext"
	corehttp "grovehub/libs/core/http"
)

const maxResponseBytes int64 = 1 << 20

var (
	ErrContextRequired       = errors.New("Platform HTTP client requires a context")
	ErrClientRequired        = errors.New("Platform HTTP client is required")
	ErrConfigurationRequired = errors.New("Platform HTTP client requires a base URL and HTTP client")
)

func Call[Response any](ctx context.Context, client *http.Client, baseURL, method, path string, body any) (Response, error) {
	return CallWithHeaders[Response](ctx, client, baseURL, method, path, body, nil)
}

// CallWithHeaders performs the normal Platform envelope call with operation-specific
// trusted headers such as the opaque identity proof used by session resolution.
func CallWithHeaders[Response any](ctx context.Context, client *http.Client, baseURL, method, path string, body any, headers http.Header) (Response, error) {
	result, _, err := CallWithResponseHeaders[Response](ctx, client, baseURL, method, path, body, headers)
	return result, err
}

// CallWithResponseHeaders also returns upstream headers for contracts such as
// Identity login whose opaque session credentials are issued as Set-Cookie.
func CallWithResponseHeaders[Response any](ctx context.Context, client *http.Client, baseURL, method, path string, body any, headers http.Header) (Response, http.Header, error) {
	var result Response
	if ctx == nil {
		return result, nil, ErrContextRequired
	}
	if client == nil {
		return result, nil, ErrClientRequired
	}
	var encoded []byte
	var err error
	if body != nil {
		encoded, err = json.Marshal(body)
		if err != nil {
			return result, nil, err
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, baseURL+path, bytes.NewReader(encoded))
	if err != nil {
		return result, nil, err
	}
	request.Header.Set("Accept", "application/json")
	for name, values := range headers {
		for _, value := range values {
			request.Header.Add(name, value)
		}
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	metadata := headercontext.FromContext(ctx)
	if metadata.IdempotencyKey != "" {
		request.Header.Set("Idempotency-Key", metadata.IdempotencyKey)
	}
	if metadata.CorrelationID != "" {
		request.Header.Set(corehttp.CorrelationID, metadata.CorrelationID)
	}
	if metadata.RequestID != "" {
		request.Header.Set(corehttp.RequestID, metadata.RequestID)
	}
	response, err := client.Do(request)
	if err != nil {
		return result, nil, err
	}
	responseHeaders := response.Header.Clone()
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return result, responseHeaders, err
	}
	if int64(len(responseBody)) > maxResponseBytes {
		return result, responseHeaders, fmt.Errorf("Platform response exceeds %d bytes", maxResponseBytes)
	}
	if response.StatusCode == http.StatusNoContent {
		return result, responseHeaders, nil
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return result, responseHeaders, remoteError(response.StatusCode, responseBody)
	}
	var envelope corehttp.Success[Response]
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return result, responseHeaders, err
	}
	if !envelope.Success {
		return result, responseHeaders, fmt.Errorf("Platform returned an invalid success envelope")
	}
	return envelope.Data, responseHeaders, nil
}

func remoteError(status int, body []byte) error {
	var envelope corehttp.Error[json.RawMessage]
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Success || envelope.ErrorCode == "" || envelope.HTTPErrorCode != status {
		return fmt.Errorf("Platform returned HTTP %d with an invalid error envelope", status)
	}
	definition := coreerrors.NewDefinition(envelope.ErrorCode, envelope.ErrorMessage, status)
	if len(envelope.ErrorMetaData) == 0 || string(envelope.ErrorMetaData) == "null" || string(envelope.ErrorMetaData) == "{}" {
		return coreerrors.NewError(definition)
	}
	var metadata any
	if err := json.Unmarshal(envelope.ErrorMetaData, &metadata); err != nil {
		return fmt.Errorf("Platform returned invalid error metadata: %w", err)
	}
	return coreerrors.NewErrorWithMetadata(definition, metadata)
}
