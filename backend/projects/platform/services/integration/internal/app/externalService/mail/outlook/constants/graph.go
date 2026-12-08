package constants

const (
	GraphBaseURL             = "https://graph.microsoft.com/v1.0"
	DeltaResourcePathPattern = `(?i)^/v1[.]0/me/mailfolders(?:/[^/]{1,512}|[(]'[^/]{1,512}'[)])/messages/delta$`
)
