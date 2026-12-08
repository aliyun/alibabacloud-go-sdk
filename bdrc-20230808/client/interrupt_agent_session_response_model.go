// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInterruptAgentSessionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *InterruptAgentSessionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *InterruptAgentSessionResponse
	GetStatusCode() *int32
	SetBody(v *InterruptAgentSessionResponseBody) *InterruptAgentSessionResponse
	GetBody() *InterruptAgentSessionResponseBody
}

type InterruptAgentSessionResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *InterruptAgentSessionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s InterruptAgentSessionResponse) String() string {
	return dara.Prettify(s)
}

func (s InterruptAgentSessionResponse) GoString() string {
	return s.String()
}

func (s *InterruptAgentSessionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InterruptAgentSessionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *InterruptAgentSessionResponse) GetBody() *InterruptAgentSessionResponseBody {
	return s.Body
}

func (s *InterruptAgentSessionResponse) SetHeaders(v map[string]*string) *InterruptAgentSessionResponse {
	s.Headers = v
	return s
}

func (s *InterruptAgentSessionResponse) SetStatusCode(v int32) *InterruptAgentSessionResponse {
	s.StatusCode = &v
	return s
}

func (s *InterruptAgentSessionResponse) SetBody(v *InterruptAgentSessionResponseBody) *InterruptAgentSessionResponse {
	s.Body = v
	return s
}

func (s *InterruptAgentSessionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
