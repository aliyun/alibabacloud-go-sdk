// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieAgentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLoopieAgentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLoopieAgentResponse
	GetStatusCode() *int32
	SetBody(v *CreateLoopieAgentResponseBody) *CreateLoopieAgentResponse
	GetBody() *CreateLoopieAgentResponseBody
}

type CreateLoopieAgentResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLoopieAgentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLoopieAgentResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieAgentResponse) GoString() string {
	return s.String()
}

func (s *CreateLoopieAgentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLoopieAgentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLoopieAgentResponse) GetBody() *CreateLoopieAgentResponseBody {
	return s.Body
}

func (s *CreateLoopieAgentResponse) SetHeaders(v map[string]*string) *CreateLoopieAgentResponse {
	s.Headers = v
	return s
}

func (s *CreateLoopieAgentResponse) SetStatusCode(v int32) *CreateLoopieAgentResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLoopieAgentResponse) SetBody(v *CreateLoopieAgentResponseBody) *CreateLoopieAgentResponse {
	s.Body = v
	return s
}

func (s *CreateLoopieAgentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
