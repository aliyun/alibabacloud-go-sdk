// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTunnelRoutesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTunnelRoutesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTunnelRoutesResponse
	GetStatusCode() *int32
	SetBody(v *ListTunnelRoutesResponseBody) *ListTunnelRoutesResponse
	GetBody() *ListTunnelRoutesResponseBody
}

type ListTunnelRoutesResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTunnelRoutesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTunnelRoutesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTunnelRoutesResponse) GoString() string {
	return s.String()
}

func (s *ListTunnelRoutesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTunnelRoutesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTunnelRoutesResponse) GetBody() *ListTunnelRoutesResponseBody {
	return s.Body
}

func (s *ListTunnelRoutesResponse) SetHeaders(v map[string]*string) *ListTunnelRoutesResponse {
	s.Headers = v
	return s
}

func (s *ListTunnelRoutesResponse) SetStatusCode(v int32) *ListTunnelRoutesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTunnelRoutesResponse) SetBody(v *ListTunnelRoutesResponseBody) *ListTunnelRoutesResponse {
	s.Body = v
	return s
}

func (s *ListTunnelRoutesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
