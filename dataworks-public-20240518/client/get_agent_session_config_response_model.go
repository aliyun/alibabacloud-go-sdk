// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentSessionConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentSessionConfigResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentSessionConfigResponseBody) *GetAgentSessionConfigResponse
	GetBody() *GetAgentSessionConfigResponseBody
}

type GetAgentSessionConfigResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentSessionConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentSessionConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigResponse) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentSessionConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentSessionConfigResponse) GetBody() *GetAgentSessionConfigResponseBody {
	return s.Body
}

func (s *GetAgentSessionConfigResponse) SetHeaders(v map[string]*string) *GetAgentSessionConfigResponse {
	s.Headers = v
	return s
}

func (s *GetAgentSessionConfigResponse) SetStatusCode(v int32) *GetAgentSessionConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentSessionConfigResponse) SetBody(v *GetAgentSessionConfigResponseBody) *GetAgentSessionConfigResponse {
	s.Body = v
	return s
}

func (s *GetAgentSessionConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
