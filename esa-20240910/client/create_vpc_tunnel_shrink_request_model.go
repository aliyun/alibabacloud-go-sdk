// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcTunnelShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateVpcTunnelShrinkRequest
	GetDescription() *string
	SetName(v string) *CreateVpcTunnelShrinkRequest
	GetName() *string
	SetRoutesShrink(v string) *CreateVpcTunnelShrinkRequest
	GetRoutesShrink() *string
}

type CreateVpcTunnelShrinkRequest struct {
	// The description. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Office VPC back-to-origin tunnel
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the VPC tunnel. The name must be 1 to 128 characters in length, start with a letter, and contain only letters, digits, underscores, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-vpc-tunnel
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of tunnel routes. You can specify 1 to 20 routes.
	//
	// This parameter is required.
	RoutesShrink *string `json:"Routes,omitempty" xml:"Routes,omitempty"`
}

func (s CreateVpcTunnelShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcTunnelShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateVpcTunnelShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateVpcTunnelShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateVpcTunnelShrinkRequest) GetRoutesShrink() *string {
	return s.RoutesShrink
}

func (s *CreateVpcTunnelShrinkRequest) SetDescription(v string) *CreateVpcTunnelShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateVpcTunnelShrinkRequest) SetName(v string) *CreateVpcTunnelShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateVpcTunnelShrinkRequest) SetRoutesShrink(v string) *CreateVpcTunnelShrinkRequest {
	s.RoutesShrink = &v
	return s
}

func (s *CreateVpcTunnelShrinkRequest) Validate() error {
	return dara.Validate(s)
}
