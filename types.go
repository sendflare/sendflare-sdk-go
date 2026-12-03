package sendflare_sdk_go

// PaginateReq Pagination request entity
type PaginateReq struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// PaginateResp Pagination response entity
type PaginateResp struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"pageSize"`
	TotalCount int64 `json:"totalCount"`
}

// CommonResponse Common response entity
type CommonResponse struct {
	RequestID string      `json:"requestId"`
	Code      int         `json:"code"`
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Timestamp int64       `json:"ts"`
	Data      interface{} `json:"data"`
}

// SendAttachment "SendAttachment" is the attachment payload for the public API; the "Content" field is represented as a Base64-encoded string within the JSON request body.
type SendAttachment struct {
	Filename    string `json:"filename"`
	Content     []byte `json:"content" swaggertype:"string" format:"byte"`
	ContentType string `json:"contentType,omitempty"`
	ContentID   string `json:"contentId,omitempty"`
	Disposition string `json:"disposition,omitempty"` // "attachment" denotes a standard attachment (the default), while "inline" denotes embedded content.
}

// SendEmailReq Send Email request entity
type SendEmailReq struct {
	From        string           `json:"from"`
	To          string           `json:"to"`
	Subject     string           `json:"subject"`
	Body        string           `json:"body"`
	Text        string           `json:"text,omitempty"` // The plain text version of the message.
	CC          []string         `json:"cc"`
	BCC         []string         `json:"bcc"`
	ReplyTo     []string         `json:"replyTo"`
	Attachments []SendAttachment `json:"attachments,omitempty"`
}

// SendEmailResp Send Email response entity
type SendEmailResp CommonResponse

// BatchSendEmailReq Send Email request entity
type BatchSendEmailReq struct {
	From        string           `json:"from"`
	To          []string         `json:"to"`
	Subject     string           `json:"subject"`
	Body        string           `json:"body"`
	Text        string           `json:"text,omitempty"` // The plain text version of the message.
	CC          []string         `json:"cc"`
	BCC         []string         `json:"bcc"`
	ReplyTo     []string         `json:"replyTo"`
	Attachments []SendAttachment `json:"attachments,omitempty"`
}

// BatchSendEmailResp Send Email response entity
type BatchSendEmailResp CommonResponse

// ListContactReq Get Contact list request entity
type ListContactReq struct {
	PaginateReq `json:",inline"`
	AppId       string `form:"appId"`
}

// ListContactResp Get Contact list response entity
type ListContactResp struct {
	CommonResponse `json:",inline"`
	Data           struct {
		PaginateResp `json:",inline"`
		List         []map[string]string `json:"list"`
	} `json:"data"`
}

// SaveContactReq Save contact request entity
type SaveContactReq struct {
	AppId        string            `json:"appId"`
	EmailAddress string            `json:"emailAddress"`
	Data         map[string]string `json:"data,omitempty"`
}

// SaveContactResp Save contact response entity
type SaveContactResp CommonResponse

// DeleteContactReq Delete a contact request entity
type DeleteContactReq struct {
	EmailAddress string `json:"emailAddress"`
	AppId        string `json:"appId"`
}

type DeleteContactResp CommonResponse
