// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTunnelRouteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTunnelRouteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTunnelRouteResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTunnelRouteResponseBody) *DeleteTunnelRouteResponse
	GetBody() *DeleteTunnelRouteResponseBody
}

type DeleteTunnelRouteResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTunnelRouteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTunnelRouteResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTunnelRouteResponse) GoString() string {
	return s.String()
}

func (s *DeleteTunnelRouteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTunnelRouteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTunnelRouteResponse) GetBody() *DeleteTunnelRouteResponseBody {
	return s.Body
}

func (s *DeleteTunnelRouteResponse) SetHeaders(v map[string]*string) *DeleteTunnelRouteResponse {
	s.Headers = v
	return s
}

func (s *DeleteTunnelRouteResponse) SetStatusCode(v int32) *DeleteTunnelRouteResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTunnelRouteResponse) SetBody(v *DeleteTunnelRouteResponseBody) *DeleteTunnelRouteResponse {
	s.Body = v
	return s
}

func (s *DeleteTunnelRouteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
