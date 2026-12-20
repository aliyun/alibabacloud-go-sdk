// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrepareMcpAuthorizationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PrepareMcpAuthorizationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PrepareMcpAuthorizationResponse
	GetStatusCode() *int32
	SetBody(v *PrepareMcpAuthorizationResponseBody) *PrepareMcpAuthorizationResponse
	GetBody() *PrepareMcpAuthorizationResponseBody
}

type PrepareMcpAuthorizationResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PrepareMcpAuthorizationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PrepareMcpAuthorizationResponse) String() string {
	return dara.Prettify(s)
}

func (s PrepareMcpAuthorizationResponse) GoString() string {
	return s.String()
}

func (s *PrepareMcpAuthorizationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PrepareMcpAuthorizationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PrepareMcpAuthorizationResponse) GetBody() *PrepareMcpAuthorizationResponseBody {
	return s.Body
}

func (s *PrepareMcpAuthorizationResponse) SetHeaders(v map[string]*string) *PrepareMcpAuthorizationResponse {
	s.Headers = v
	return s
}

func (s *PrepareMcpAuthorizationResponse) SetStatusCode(v int32) *PrepareMcpAuthorizationResponse {
	s.StatusCode = &v
	return s
}

func (s *PrepareMcpAuthorizationResponse) SetBody(v *PrepareMcpAuthorizationResponseBody) *PrepareMcpAuthorizationResponse {
	s.Body = v
	return s
}

func (s *PrepareMcpAuthorizationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
