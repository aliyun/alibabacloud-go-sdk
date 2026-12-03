// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTunnelRouteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateTunnelRouteRequest
	GetDescription() *string
	SetTunnelRouteId(v int64) *UpdateTunnelRouteRequest
	GetTunnelRouteId() *int64
}

type UpdateTunnelRouteRequest struct {
	// The description of the tunnel route. The description can be up to 512 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Production cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the tunnel route. Both the route and its parent tunnel must be in the active state.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567891
	TunnelRouteId *int64 `json:"TunnelRouteId,omitempty" xml:"TunnelRouteId,omitempty"`
}

func (s UpdateTunnelRouteRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTunnelRouteRequest) GoString() string {
	return s.String()
}

func (s *UpdateTunnelRouteRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateTunnelRouteRequest) GetTunnelRouteId() *int64 {
	return s.TunnelRouteId
}

func (s *UpdateTunnelRouteRequest) SetDescription(v string) *UpdateTunnelRouteRequest {
	s.Description = &v
	return s
}

func (s *UpdateTunnelRouteRequest) SetTunnelRouteId(v int64) *UpdateTunnelRouteRequest {
	s.TunnelRouteId = &v
	return s
}

func (s *UpdateTunnelRouteRequest) Validate() error {
	return dara.Validate(s)
}
