// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTunnelRouteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateTunnelRouteResponseBody
	GetRequestId() *string
	SetStatus(v string) *UpdateTunnelRouteResponseBody
	GetStatus() *string
	SetTunnelRouteId(v int64) *UpdateTunnelRouteResponseBody
	GetTunnelRouteId() *int64
}

type UpdateTunnelRouteResponseBody struct {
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
	// active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the tunnel route.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s UpdateTunnelRouteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTunnelRouteResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTunnelRouteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTunnelRouteResponseBody) GetStatus() *string {
	return s.Status
}

func (s *UpdateTunnelRouteResponseBody) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *UpdateTunnelRouteResponseBody) SetRequestId(v string) *UpdateTunnelRouteResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTunnelRouteResponseBody) SetStatus(v string) *UpdateTunnelRouteResponseBody {
	s.Status = &v
	return s
}

func (s *UpdateTunnelRouteResponseBody) SetTunnelRouteId(v int64) *UpdateTunnelRouteResponseBody {
	s.TunnelRouteId = &v
	return s
}

func (s *UpdateTunnelRouteResponseBody) Validate() error {
	return dara.Validate(s)
}
