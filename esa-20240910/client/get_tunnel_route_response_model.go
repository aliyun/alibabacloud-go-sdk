// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTunnelRouteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTunnelRouteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTunnelRouteResponse
	GetStatusCode() *int32
	SetBody(v *GetTunnelRouteResponseBody) *GetTunnelRouteResponse
	GetBody() *GetTunnelRouteResponseBody
}

type GetTunnelRouteResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTunnelRouteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTunnelRouteResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteResponse) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTunnelRouteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTunnelRouteResponse) GetBody() *GetTunnelRouteResponseBody {
	return s.Body
}

func (s *GetTunnelRouteResponse) SetHeaders(v map[string]*string) *GetTunnelRouteResponse {
	s.Headers = v
	return s
}

func (s *GetTunnelRouteResponse) SetStatusCode(v int32) *GetTunnelRouteResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTunnelRouteResponse) SetBody(v *GetTunnelRouteResponseBody) *GetTunnelRouteResponse {
	s.Body = v
	return s
}

func (s *GetTunnelRouteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
