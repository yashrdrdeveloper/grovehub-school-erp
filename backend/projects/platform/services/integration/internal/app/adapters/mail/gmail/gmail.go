package gmail

import (
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	impl "grovehub/services/integration/internal/app/adapters/mail/gmail/impl"
)

// Public Gmail adapter contracts and factories. Concrete provider
// operations, OAuth and transport behavior live in gmail/impl.
type Client = impl.Client

type Token = impl.Token

type MailProfile = impl.MailProfile

type SentMessage = impl.SentMessage

type Message = impl.Message

type MessagePage = impl.MessagePage

type HistoryChange = impl.HistoryChange

type HistoryPage = impl.HistoryPage

type PushNotification = mailcapability.PushNotification

type PushVerifier = impl.PushVerifier

type Provider = impl.Provider

type StatusError = impl.StatusError

var ErrExpiredHistory = impl.ErrExpiredHistory

var New = impl.New

var NewClient = impl.NewClient

var RegisterActions = impl.RegisterActions

var NewStrategy = impl.NewStrategy

var NewPushVerifier = impl.NewPushVerifier

var DecodePush mailcapability.PushDecoder = impl.DecodePush
