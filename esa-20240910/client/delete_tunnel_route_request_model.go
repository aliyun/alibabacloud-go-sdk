// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTunnelRouteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTunnelRouteId(v int64) *DeleteTunnelRouteRequest
	GetTunnelRouteId() *int64
}

type DeleteTunnelRouteRequest struct {
	// The ID of the tunnel route. Both the route and its parent tunnel must be in the active state, and the route must not be referenced.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s DeleteTunnelRouteRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTunnelRouteRequest) GoString() string {
	return s.String()
}

func (s *DeleteTunnelRouteRequest) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *DeleteTunnelRouteRequest) SetTunnelRouteId(v int64) *DeleteTunnelRouteRequest {
	s.TunnelRouteId = &v
	return s
}

func (s *DeleteTunnelRouteRequest) Validate() error {
	return dara.Validate(s)
}
