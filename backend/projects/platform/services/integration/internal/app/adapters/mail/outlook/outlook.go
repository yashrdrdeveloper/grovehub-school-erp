package outlook

import (
	impl "grovehub/services/integration/internal/app/adapters/mail/outlook/impl"
)

// Public Outlook provider API. Concrete Graph and OAuth behavior is in impl.
type Client = impl.Client

type Provider = impl.Provider

type Message = impl.Message

type MessagePage = impl.MessagePage

type DeltaPage = impl.DeltaPage

type SendResult = impl.SendResult

type StatusError = impl.StatusError

var New = impl.New

var NewClient = impl.NewClient

var RegisterActions = impl.RegisterActions

var NewStrategy = impl.NewStrategy
