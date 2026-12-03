// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTunnelRouteResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTunnelRouteResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTunnelRouteResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTunnelRouteResponseBody) *UpdateTunnelRouteResponse
	GetBody() *UpdateTunnelRouteResponseBody
}

type UpdateTunnelRouteResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTunnelRouteResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTunnelRouteResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTunnelRouteResponse) GoString() string {
	return s.String()
}

func (s *UpdateTunnelRouteResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTunnelRouteResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTunnelRouteResponse) GetBody() *UpdateTunnelRouteResponseBody {
	return s.Body
}

func (s *UpdateTunnelRouteResponse) SetHeaders(v map[string]*string) *UpdateTunnelRouteResponse {
	s.Headers = v
	return s
}

func (s *UpdateTunnelRouteResponse) SetStatusCode(v int32) *UpdateTunnelRouteResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTunnelRouteResponse) SetBody(v *UpdateTunnelRouteResponseBody) *UpdateTunnelRouteResponse {
	s.Body = v
	return s
}

func (s *UpdateTunnelRouteResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
