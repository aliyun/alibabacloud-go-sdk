// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTunnelRouteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateTunnelRouteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateTunnelRouteResponse
	GetStatusCode() *int32
	SetBody(v *CreateTunnelRouteResponseBody) *CreateTunnelRouteResponse
	GetBody() *CreateTunnelRouteResponseBody
}

type CreateTunnelRouteResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateTunnelRouteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateTunnelRouteResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateTunnelRouteResponse) GoString() string {
	return s.String()
}

func (s *CreateTunnelRouteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateTunnelRouteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateTunnelRouteResponse) GetBody() *CreateTunnelRouteResponseBody {
	return s.Body
}

func (s *CreateTunnelRouteResponse) SetHeaders(v map[string]*string) *CreateTunnelRouteResponse {
	s.Headers = v
	return s
}

func (s *CreateTunnelRouteResponse) SetStatusCode(v int32) *CreateTunnelRouteResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateTunnelRouteResponse) SetBody(v *CreateTunnelRouteResponseBody) *CreateTunnelRouteResponse {
	s.Body = v
	return s
}

func (s *CreateTunnelRouteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
