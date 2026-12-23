// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanMessagesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSessionScanMessagesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSessionScanMessagesResponse
	GetStatusCode() *int32
	SetBody(v *ListSessionScanMessagesResponseBody) *ListSessionScanMessagesResponse
	GetBody() *ListSessionScanMessagesResponseBody
}

type ListSessionScanMessagesResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSessionScanMessagesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSessionScanMessagesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponse) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSessionScanMessagesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSessionScanMessagesResponse) GetBody() *ListSessionScanMessagesResponseBody {
	return s.Body
}

func (s *ListSessionScanMessagesResponse) SetHeaders(v map[string]*string) *ListSessionScanMessagesResponse {
	s.Headers = v
	return s
}

func (s *ListSessionScanMessagesResponse) SetStatusCode(v int32) *ListSessionScanMessagesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSessionScanMessagesResponse) SetBody(v *ListSessionScanMessagesResponseBody) *ListSessionScanMessagesResponse {
	s.Body = v
	return s
}

func (s *ListSessionScanMessagesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
