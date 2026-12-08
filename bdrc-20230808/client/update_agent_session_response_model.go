// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentSessionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAgentSessionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAgentSessionResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAgentSessionResponseBody) *UpdateAgentSessionResponse
	GetBody() *UpdateAgentSessionResponseBody
}

type UpdateAgentSessionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAgentSessionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAgentSessionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentSessionResponse) GoString() string {
	return s.String()
}

func (s *UpdateAgentSessionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAgentSessionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAgentSessionResponse) GetBody() *UpdateAgentSessionResponseBody {
	return s.Body
}

func (s *UpdateAgentSessionResponse) SetHeaders(v map[string]*string) *UpdateAgentSessionResponse {
	s.Headers = v
	return s
}

func (s *UpdateAgentSessionResponse) SetStatusCode(v int32) *UpdateAgentSessionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAgentSessionResponse) SetBody(v *UpdateAgentSessionResponseBody) *UpdateAgentSessionResponse {
	s.Body = v
	return s
}

func (s *UpdateAgentSessionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
