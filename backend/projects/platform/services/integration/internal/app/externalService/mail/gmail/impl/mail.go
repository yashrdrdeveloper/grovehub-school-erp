package impl

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	gmailconstants "grovehub/services/integration/internal/app/externalService/mail/gmail/constants"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	mailhelpers "grovehub/services/integration/internal/app/providers/mailprovider/helpers"
	"net/http"
	"net/url"
	"strings"
)

type MailProfile struct {
	EmailAddress string `json:"emailAddress"`
	HistoryID    string `json:"historyId"`
}

type SentMessage struct {
	ID       string `json:"id"`
	ThreadID string `json:"threadId"`
}

type Message struct {
	ID           string          `json:"id"`
	ThreadID     string          `json:"threadId"`
	HistoryID    string          `json:"historyId"`
	LabelIDs     []string        `json:"labelIds"`
	Snippet      string          `json:"snippet,omitempty"`
	SizeEstimate int64           `json:"sizeEstimate,omitempty"`
	InternalDate string          `json:"internalDate,omitempty"`
	Payload      json.RawMessage `json:"payload,omitempty"`
}

type MessagePage struct {
	Messages      []Message `json:"messages"`
	NextPageToken string    `json:"nextPageToken"`
}

type HistoryChange struct {
	MessagesAdded []struct {
		Message Message `json:"message"`
	} `json:"messagesAdded"`
	MessagesDeleted []struct {
		Message Message `json:"message"`
	} `json:"messagesDeleted"`
	LabelsAdded []struct {
		Message Message `json:"message"`
	} `json:"labelsAdded"`
	LabelsRemoved []struct {
		Message Message `json:"message"`
	} `json:"labelsRemoved"`
}

type HistoryPage struct {
	History       []HistoryChange `json:"history"`
	NextPageToken string          `json:"nextPageToken"`
	HistoryID     string          `json:"historyId"`
}

var ErrExpiredHistory = errors.New("gmail history cursor expired")

func (c *Client) Profile(ctx context.Context, t Token) (MailProfile, error) {
	var profile MailProfile
	if err := c.do(ctx, t, http.MethodGet, "/profile", nil, &profile); err != nil {
		return MailProfile{}, err
	}
	if profile.EmailAddress == "" || profile.HistoryID == "" {
		return MailProfile{}, errors.New(errorconstants.GMAILProfileMissingMailboxOrHistoryCursorMessage)
	}
	return profile, nil
}

func (c *Client) HistoryID(ctx context.Context, t Token) (string, error) {
	profile, err := c.Profile(ctx, t)
	return profile.HistoryID, err
}

func (c *Client) Messages(ctx context.Context, t Token, page string) (MessagePage, error) {
	var p MessagePage
	query := url.Values{gmailconstants.MaximumResultsParameter: {gmailconstants.MaximumResultsPerPage}}
	if page != "" {
		query.Set(gmailconstants.PageTokenParameter, page)
	}
	err := c.do(ctx, t, http.MethodGet, gmailconstants.MessageResourcePath+"?"+query.Encode(), nil, &p)
	return p, err
}

func (c *Client) MessageMetadata(ctx context.Context, t Token, id string) (Message, error) {
	var m Message
	// Full format is an ephemeral provider response, not an Integration record.
	err := c.do(ctx, t, http.MethodGet, gmailconstants.MessageResourcePath+"/"+url.PathEscape(id)+"?"+gmailconstants.FullMessageFormatParameter, nil, &m)
	return m, err
}

func (c *Client) History(ctx context.Context, t Token, startID, page string) (HistoryPage, error) {
	var p HistoryPage
	if startID == "" {
		return p, errors.New(errorconstants.MissingGMAILStartHistoryIdMessage)
	}
	query := url.Values{gmailconstants.StartHistoryIDParameter: {startID}, gmailconstants.MaximumResultsParameter: {gmailconstants.MaximumResultsPerPage}}
	if page != "" {
		query.Set(gmailconstants.PageTokenParameter, page)
	}
	path := gmailconstants.HistoryResourcePath + "?" + query.Encode()
	err := c.do(ctx, t, http.MethodGet, path, nil, &p)
	if err != nil {
		if providerhelpers.HTTPStatus(err) == http.StatusNotFound {
			return p, ErrExpiredHistory
		}
		return p, err
	}
	return p, nil
}

// Send builds RFC 5322/MIME on the server and translates it to Gmail's
// base64url request format. The authenticated mailbox is the sender.
func (c *Client) Send(ctx context.Context, t Token, request maildto.Send) (SentMessage, error) {
	profile, err := c.Profile(ctx, t)
	if err != nil {
		return SentMessage{}, err
	}
	raw, err := mailhelpers.BuildMIME(profile.EmailAddress, request)
	if err != nil {
		return SentMessage{}, providerhelpers.ErrInvalidActionInput
	}
	return c.SendRaw(ctx, t, base64.RawURLEncoding.EncodeToString(raw))
}

// SendRaw submits an RFC 5322 message encoded as base64url.
// The caller (eventually Communication) owns its message and delivery state.
func (c *Client) SendRaw(ctx context.Context, t Token, raw string) (SentMessage, error) {
	var sent SentMessage
	if len(raw) == 0 || len(raw) > 8*1024*1024 {
		return sent, errors.New(errorconstants.InvalidRawEmailSizeMessage)
	}
	if _, err := base64.RawURLEncoding.DecodeString(raw); err != nil {
		return sent, errors.New(errorconstants.InvalidBase64urlEmailMessage)
	}
	err := c.do(ctx, t, http.MethodPost, "/messages/send", map[string]string{"raw": raw}, &sent)
	return sent, err
}

// Attachment converts Gmail's base64url response to standard base64.
// Attachment returns Gmail's base64url-encoded attachment bytes without
// creating any Integration-owned attachment record.
func (c *Client) Attachment(ctx context.Context, t Token, messageID, attachmentID string) (maildto.AttachmentData, error) {
	if messageID == "" || attachmentID == "" || len(messageID) > 512 || len(attachmentID) > 512 {
		return maildto.AttachmentData{}, providerhelpers.ErrInvalidActionInput
	}
	var result struct {
		AttachmentID string `json:"attachmentId,omitempty"`
		Size         int64  `json:"size"`
		Data         string `json:"data"`
	}
	err := c.do(ctx, t, http.MethodGet,
		"/messages/"+url.PathEscape(messageID)+"/attachments/"+url.PathEscape(attachmentID),
		nil, &result)
	if err != nil {
		return maildto.AttachmentData{}, err
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(result.Data, "="))
	if err != nil {
		return maildto.AttachmentData{}, providerhelpers.ErrProviderUnavailable
	}
	return maildto.AttachmentData{
		AttachmentID: attachmentID, Size: int64(len(data)),
		ContentBase64: base64.StdEncoding.EncodeToString(data),
	}, nil
}
