// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendAgentMessageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SendAgentMessageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SendAgentMessageResponse
	GetStatusCode() *int32
	SetBody(v *SendAgentMessageResponseBody) *SendAgentMessageResponse
	GetBody() *SendAgentMessageResponseBody
}

type SendAgentMessageResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendAgentMessageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendAgentMessageResponse) String() string {
	return dara.Prettify(s)
}

func (s SendAgentMessageResponse) GoString() string {
	return s.String()
}

func (s *SendAgentMessageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SendAgentMessageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SendAgentMessageResponse) GetBody() *SendAgentMessageResponseBody {
	return s.Body
}

func (s *SendAgentMessageResponse) SetHeaders(v map[string]*string) *SendAgentMessageResponse {
	s.Headers = v
	return s
}

func (s *SendAgentMessageResponse) SetStatusCode(v int32) *SendAgentMessageResponse {
	s.StatusCode = &v
	return s
}

func (s *SendAgentMessageResponse) SetBody(v *SendAgentMessageResponseBody) *SendAgentMessageResponse {
	s.Body = v
	return s
}

func (s *SendAgentMessageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
