// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTunnelRouteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateTunnelRouteResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateTunnelRouteResponseBody
	GetStatus() *string
	SetTunnelRouteId(v int64) *CreateTunnelRouteResponseBody
	GetTunnelRouteId() *int64
}

type CreateTunnelRouteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The tunnel route status.
	//
	// example:
	//
	// init
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The tunnel route ID.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s CreateTunnelRouteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateTunnelRouteResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTunnelRouteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateTunnelRouteResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateTunnelRouteResponseBody) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *CreateTunnelRouteResponseBody) SetRequestId(v string) *CreateTunnelRouteResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateTunnelRouteResponseBody) SetStatus(v string) *CreateTunnelRouteResponseBody {
	s.Status = &v
	return s
}

func (s *CreateTunnelRouteResponseBody) SetTunnelRouteId(v int64) *CreateTunnelRouteResponseBody {
	s.TunnelRouteId = &v
	return s
}

func (s *CreateTunnelRouteResponseBody) Validate() error {
	return dara.Validate(s)
}
