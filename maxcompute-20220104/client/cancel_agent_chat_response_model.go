// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentChatResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelAgentChatResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelAgentChatResponse
	GetStatusCode() *int32
	SetBody(v *CancelAgentChatResponseBody) *CancelAgentChatResponse
	GetBody() *CancelAgentChatResponseBody
}

type CancelAgentChatResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelAgentChatResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelAgentChatResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentChatResponse) GoString() string {
	return s.String()
}

func (s *CancelAgentChatResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelAgentChatResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelAgentChatResponse) GetBody() *CancelAgentChatResponseBody {
	return s.Body
}

func (s *CancelAgentChatResponse) SetHeaders(v map[string]*string) *CancelAgentChatResponse {
	s.Headers = v
	return s
}

func (s *CancelAgentChatResponse) SetStatusCode(v int32) *CancelAgentChatResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelAgentChatResponse) SetBody(v *CancelAgentChatResponseBody) *CancelAgentChatResponse {
	s.Body = v
	return s
}

func (s *CancelAgentChatResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
