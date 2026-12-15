package constants

const (
	TextPlainMediaType       = "text/plain"
	FormURLEncodedMediaType  = "application/x-www-form-urlencoded"
	JSONMediaType            = "application/json"
	BearerPrefix             = "Bearer "
	TextHTMLMediaType        = "text/html"
	MultipartAlternativeType = "multipart/alternative"
	MultipartMixedType       = "multipart/mixed"
	MultipartPrefix          = "multipart/"
	UTF8Charset              = "UTF-8"
	UTF8Encoding             = "utf-8"
	Base64TransferEncoding   = "base64"
	MIMEVersion              = "1.0"
	MaximumEncodedLineLength = 76
	CRLF                     = "\r\n"

	HeaderFrom                    = "From"
	HeaderAuthorization           = "Authorization"
	HeaderTo                      = "To"
	HeaderCC                      = "Cc"
	HeaderBCC                     = "Bcc"
	HeaderReplyTo                 = "Reply-To"
	HeaderSubject                 = "Subject"
	HeaderMIMEVersion             = "MIME-Version"
	HeaderContentType             = "Content-Type"
	HeaderContentTransferEncoding = "Content-Transfer-Encoding"
	HeaderContentDisposition      = "Content-Disposition"
	HeaderContentID               = "Content-ID"
	AttachmentDisposition         = "attachment"
	InlineDisposition             = "inline"
	AttachmentNameParameter       = "name"
	AttachmentFilenameParameter   = "filename"
	ContentIDTrimCharacters       = "<>"
	ContentIDWrapperFormat        = "<%s>"

	CharsetParameter         = "; charset="
	BoundaryParameter        = "; boundary="
	HeaderValueSeparator     = ": "
	AddressListSeparator     = ", "
	HeaderLineFormat         = "%s: %s" + CRLF
	SubjectLineFormat        = HeaderSubject + ": %s" + CRLF + HeaderMIMEVersion + ": " + MIMEVersion + CRLF
	ContentTypeLineFormat    = HeaderContentType + ": %s" + CRLF
	MultipartMixedLineFormat = HeaderContentType + ": " + MultipartMixedType + BoundaryParameter + "%q" + CRLF + CRLF
)
