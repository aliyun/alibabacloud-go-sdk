// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTunnelRouteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteTunnelRouteResponseBody
	GetRequestId() *string
	SetStatus(v string) *DeleteTunnelRouteResponseBody
	GetStatus() *string
	SetTunnelRouteId(v int64) *DeleteTunnelRouteResponseBody
	GetTunnelRouteId() *int64
}

type DeleteTunnelRouteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the tunnel route.
	//
	// example:
	//
	// deleted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tunnel route.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s DeleteTunnelRouteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteTunnelRouteResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteTunnelRouteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteTunnelRouteResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DeleteTunnelRouteResponseBody) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *DeleteTunnelRouteResponseBody) SetRequestId(v string) *DeleteTunnelRouteResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteTunnelRouteResponseBody) SetStatus(v string) *DeleteTunnelRouteResponseBody {
	s.Status = &v
	return s
}

func (s *DeleteTunnelRouteResponseBody) SetTunnelRouteId(v int64) *DeleteTunnelRouteResponseBody {
	s.TunnelRouteId = &v
	return s
}

func (s *DeleteTunnelRouteResponseBody) Validate() error {
	return dara.Validate(s)
}
