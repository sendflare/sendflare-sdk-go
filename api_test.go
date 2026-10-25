package sendflare_sdk_go

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

var (
	token = "test-token"
	appId = "f5e3886a19674edc9a6b3abf41900ead"
)

func TestNewSendflare(t *testing.T) {
	mockTransport(t, nil)
	t.Run("NewSendflare", func(t *testing.T) {
		t.Log(NewSendflare(token))
	})
}

func TestSend(t *testing.T) {
	mockTransport(t, nil)
	t.Run("Send", func(t *testing.T) {
		req := SendEmailReq{
			From:    "test@example.com",
			To:      "receive@example.com",
			Subject: "test email available",
			Body:    "test email",
			CC:      []string{"cc@example.com"},
			BCC:     []string{"bcc@example.com"},
		}
		t.Log(req)
		t.Log(NewSendflare(token).SendEmail(req))
	})
}

func TestBatchSendEmail(t *testing.T) {
	mockTransport(t, nil)
	t.Run("BatchSendEmail", func(t *testing.T) {
		req := BatchSendEmailReq{
			From:    "test@example.com",
			To:      []string{"test@example.com"},
			Subject: "test email available",
			Body:    "test email",
		}
		t.Log(req)
		t.Log(NewSendflare(token).BatchSendEmail(req))
	})
}

func TestGetContactList(t *testing.T) {
	mockTransport(t, nil)
	t.Run("GetContactList", func(t *testing.T) {
		req := ListContactReq{
			AppId: appId,
			PaginateReq: PaginateReq{
				PageSize: 10,
				Page:     1,
			},
		}
		t.Log(req)
		t.Log(NewSendflare(token).GetContactList(req))
	})
}

func TestSaveContact(t *testing.T) {
	mockTransport(t, nil)
	t.Run("SaveContact", func(t *testing.T) {
		req := SaveContactReq{
			AppId:        appId,
			EmailAddress: "test@example.com",
			Data: map[string]string{
				"firstName": "John",
				"lastName":  "Doe",
			},
		}
		t.Log(req)
		t.Log(NewSendflare(token).SaveContact(req))
	})
}

func TestDeleteContact(t *testing.T) {
	mockTransport(t, nil)
	t.Run("DeleteContact", func(t *testing.T) {
		req := DeleteContactReq{
			AppId:        appId,
			EmailAddress: "test@example.com",
		}
		t.Log(req)
		t.Log(NewSendflare(token).DeleteContact(req))
	})
}

// Intercept the SDK's HTTP transport so tests never send real emails.
type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func mockTransport(t *testing.T, check func(*http.Request)) {
	t.Helper()
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = testRoundTripper(func(req *http.Request) (*http.Response, error) {
		if check != nil {
			check(req)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"success":true,"code":0,"requestId":"test-request","data":{}}`)),
		}, nil
	})
}

func TestSendAttachments(t *testing.T) {
	for _, batch := range []bool{false, true} {
		name, path := "single", "/v1/send"
		if batch {
			name, path = "batch", "/v1/batchSend"
		}
		t.Run(name, func(t *testing.T) {
			for _, tc := range []struct {
				name        string
				attachments []SendAttachment
				want        string
			}{
				{name: "omitted", want: `null`},
				{name: "empty", attachments: []SendAttachment{}, want: `null`},
				{
					name: "regular and inline",
					attachments: []SendAttachment{
						{Filename: "文件.bin", Content: []byte{0, 255, 1, 128}},
						{Filename: "logo.png", Content: []byte("hello"), ContentType: "image/png", ContentID: "logo", Disposition: "inline"},
						{Filename: "notes.txt", Content: []byte{}, ContentType: "text/plain", Disposition: "attachment"},
					},
					want: `[{"filename":"文件.bin","content":"AP8BgA=="},{"filename":"logo.png","content":"aGVsbG8=","contentType":"image/png","contentId":"logo","disposition":"inline"},{"filename":"notes.txt","content":"","contentType":"text/plain","disposition":"attachment"}]`,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					calls := 0
					mockTransport(t, func(req *http.Request) {
						calls++
						if req.Method != "POST" || req.URL.Path != path {
							t.Fatalf("unexpected endpoint: %s %s", req.Method, req.URL.Path)
						}
						if req.Header.Get("Authorization") != "Bearer test-token" || req.Header.Get("Content-Type") != "application/json" {
							t.Fatal("unexpected request headers")
						}
						var payload map[string]interface{}
						if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
							t.Fatal(err)
						}
						var want interface{}
						if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
							t.Fatal(err)
						}
						got, exists := payload["attachments"]
						if want == nil && exists {
							t.Fatal("empty attachments must be omitted")
						}
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("attachments = %#v, want %#v", got, want)
						}
						if payload["subject"] != "attachments" || payload["body"] != `<img src="cid:logo">` {
							t.Fatal("email content changed")
						}
						if batch {
							if !reflect.DeepEqual(payload["to"], []interface{}{"to@example.com", "other@example.com"}) {
								t.Fatal("unexpected batch recipients")
							}
						} else if payload["to"] != "to@example.com" {
							t.Fatal("unexpected recipient")
						}
					})
					client := NewSendflare("test-token")
					if batch {
						resp, err := client.BatchSendEmail(BatchSendEmailReq{From: "from@example.com", To: []string{"to@example.com", "other@example.com"}, Subject: "attachments", Body: `<img src="cid:logo">`, Attachments: tc.attachments})
						if err != nil || !resp.Success || resp.RequestID != "test-request" {
							t.Fatalf("response = %+v, error = %v", resp, err)
						}
					} else {
						resp, err := client.SendEmail(SendEmailReq{From: "from@example.com", To: "to@example.com", Subject: "attachments", Body: `<img src="cid:logo">`, Attachments: tc.attachments})
						if err != nil || !resp.Success || resp.RequestID != "test-request" {
							t.Fatalf("response = %+v, error = %v", resp, err)
						}
					}
					if calls != 1 {
						t.Fatalf("got %d requests, want 1", calls)
					}
				})
			}
		})
	}
}
