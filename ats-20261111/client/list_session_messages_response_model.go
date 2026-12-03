// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionMessagesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSessionMessagesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSessionMessagesResponse
	GetStatusCode() *int32
	SetBody(v *ListSessionMessagesResponseBody) *ListSessionMessagesResponse
	GetBody() *ListSessionMessagesResponseBody
}

type ListSessionMessagesResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSessionMessagesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSessionMessagesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSessionMessagesResponse) GoString() string {
	return s.String()
}

func (s *ListSessionMessagesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSessionMessagesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSessionMessagesResponse) GetBody() *ListSessionMessagesResponseBody {
	return s.Body
}

func (s *ListSessionMessagesResponse) SetHeaders(v map[string]*string) *ListSessionMessagesResponse {
	s.Headers = v
	return s
}

func (s *ListSessionMessagesResponse) SetStatusCode(v int32) *ListSessionMessagesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSessionMessagesResponse) SetBody(v *ListSessionMessagesResponseBody) *ListSessionMessagesResponse {
	s.Body = v
	return s
}

func (s *ListSessionMessagesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
