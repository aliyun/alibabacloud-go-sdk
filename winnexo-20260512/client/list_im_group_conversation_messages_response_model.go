// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImGroupConversationMessagesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListImGroupConversationMessagesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListImGroupConversationMessagesResponse
	GetStatusCode() *int32
	SetBody(v *ListImGroupConversationMessagesResponseBody) *ListImGroupConversationMessagesResponse
	GetBody() *ListImGroupConversationMessagesResponseBody
}

type ListImGroupConversationMessagesResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListImGroupConversationMessagesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListImGroupConversationMessagesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListImGroupConversationMessagesResponse) GoString() string {
	return s.String()
}

func (s *ListImGroupConversationMessagesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListImGroupConversationMessagesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListImGroupConversationMessagesResponse) GetBody() *ListImGroupConversationMessagesResponseBody {
	return s.Body
}

func (s *ListImGroupConversationMessagesResponse) SetHeaders(v map[string]*string) *ListImGroupConversationMessagesResponse {
	s.Headers = v
	return s
}

func (s *ListImGroupConversationMessagesResponse) SetStatusCode(v int32) *ListImGroupConversationMessagesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListImGroupConversationMessagesResponse) SetBody(v *ListImGroupConversationMessagesResponseBody) *ListImGroupConversationMessagesResponse {
	s.Body = v
	return s
}

func (s *ListImGroupConversationMessagesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
