package platform

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type SchoolConfig struct {
	EnvironmentCode, TemplateID, SchoolID, Origin, KeyID, PrivateKey, OperatorIDs string
}

func canonicalID(v string) bool {
	id, err := uuid.Parse(v)
	return err == nil && id != uuid.Nil && id.String() == v
}
type schoolResponseTransport struct{ base http.RoundTripper }

func (t schoolResponseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, errors.New("missing school registry response")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(raw) > 4096 || (resp.StatusCode == 204 && len(raw) != 0) {
		return nil, errors.New("invalid school registry response")
	}
	resp.Body = io.NopCloser(strings.NewReader(string(raw)))
	return resp, nil
}
