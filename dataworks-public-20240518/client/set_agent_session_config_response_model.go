// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetAgentSessionConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetAgentSessionConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetAgentSessionConfigResponse
	GetStatusCode() *int32
	SetBody(v *SetAgentSessionConfigResponseBody) *SetAgentSessionConfigResponse
	GetBody() *SetAgentSessionConfigResponseBody
}

type SetAgentSessionConfigResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetAgentSessionConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetAgentSessionConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigResponse) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetAgentSessionConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetAgentSessionConfigResponse) GetBody() *SetAgentSessionConfigResponseBody {
	return s.Body
}

func (s *SetAgentSessionConfigResponse) SetHeaders(v map[string]*string) *SetAgentSessionConfigResponse {
	s.Headers = v
	return s
}

func (s *SetAgentSessionConfigResponse) SetStatusCode(v int32) *SetAgentSessionConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *SetAgentSessionConfigResponse) SetBody(v *SetAgentSessionConfigResponseBody) *SetAgentSessionConfigResponse {
	s.Body = v
	return s
}

func (s *SetAgentSessionConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
