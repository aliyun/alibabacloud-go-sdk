// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieAgentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLoopieAgentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLoopieAgentResponse
	GetStatusCode() *int32
	SetBody(v *GetLoopieAgentResponseBody) *GetLoopieAgentResponse
	GetBody() *GetLoopieAgentResponseBody
}

type GetLoopieAgentResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLoopieAgentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLoopieAgentResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieAgentResponse) GoString() string {
	return s.String()
}

func (s *GetLoopieAgentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLoopieAgentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLoopieAgentResponse) GetBody() *GetLoopieAgentResponseBody {
	return s.Body
}

func (s *GetLoopieAgentResponse) SetHeaders(v map[string]*string) *GetLoopieAgentResponse {
	s.Headers = v
	return s
}

func (s *GetLoopieAgentResponse) SetStatusCode(v int32) *GetLoopieAgentResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLoopieAgentResponse) SetBody(v *GetLoopieAgentResponseBody) *GetLoopieAgentResponse {
	s.Body = v
	return s
}

func (s *GetLoopieAgentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
