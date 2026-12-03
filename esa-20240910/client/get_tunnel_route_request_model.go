// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTunnelRouteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTunnelRouteId(v int64) *GetTunnelRouteRequest
	GetTunnelRouteId() *int64
}

type GetTunnelRouteRequest struct {
	// The tunnel route ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s GetTunnelRouteRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTunnelRouteRequest) GoString() string {
	return s.String()
}

func (s *GetTunnelRouteRequest) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *GetTunnelRouteRequest) SetTunnelRouteId(v int64) *GetTunnelRouteRequest {
	s.TunnelRouteId = &v
	return s
}

func (s *GetTunnelRouteRequest) Validate() error {
	return dara.Validate(s)
}
