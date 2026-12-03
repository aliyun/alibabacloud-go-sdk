// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConversationMessagesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetConversationMessagesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetConversationMessagesResponse
	GetStatusCode() *int32
	SetBody(v *GetConversationMessagesResponseBody) *GetConversationMessagesResponse
	GetBody() *GetConversationMessagesResponseBody
}

type GetConversationMessagesResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetConversationMessagesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetConversationMessagesResponse) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponse) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetConversationMessagesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetConversationMessagesResponse) GetBody() *GetConversationMessagesResponseBody {
	return s.Body
}

func (s *GetConversationMessagesResponse) SetHeaders(v map[string]*string) *GetConversationMessagesResponse {
	s.Headers = v
	return s
}

func (s *GetConversationMessagesResponse) SetStatusCode(v int32) *GetConversationMessagesResponse {
	s.StatusCode = &v
	return s
}

func (s *GetConversationMessagesResponse) SetBody(v *GetConversationMessagesResponseBody) *GetConversationMessagesResponse {
	s.Body = v
	return s
}

func (s *GetConversationMessagesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
