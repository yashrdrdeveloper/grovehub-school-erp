package impl

import (
	"context"
	"errors"
	gmailconstants "grovehub/services/integration/internal/app/adapters/mail/gmail/constants"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"net/http"
	"strconv"
	"strings"
	"time"

	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
)

var _ mailcapability.Watcher = (*Client)(nil)

func (c *Client) Watch(ctx context.Context, token string, topic string) (string, time.Time, error) {
	if !strings.HasPrefix(topic, "projects/") || !strings.Contains(topic, "/topics/") {
		return "", time.Time{}, errors.New(errorconstants.InvalidPUBSUBTopicMessage)
	}
	var p struct {
		HistoryID  string `json:"historyId"`
		Expiration string `json:"expiration"`
	}
	err := c.do(ctx, Token{AccessToken: token}, http.MethodPost, gmailconstants.WatchResourcePath, map[string]string{"topicName": topic}, &p)
	if err != nil {
		return "", time.Time{}, err
	}
	millis, err := strconv.ParseInt(p.Expiration, gmailconstants.DecimalParseBase, gmailconstants.HistoryIdentifierBitSize)
	if err != nil || p.HistoryID == "" || millis <= 0 {
		return "", time.Time{}, errors.New(errorconstants.InvalidGMAILWatchResultMessage)
	}
	return p.HistoryID, time.UnixMilli(millis).UTC(), nil
}
