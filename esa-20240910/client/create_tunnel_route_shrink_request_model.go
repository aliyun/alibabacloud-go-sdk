// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTunnelRouteShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateTunnelRouteShrinkRequest
	GetDescription() *string
	SetEndpoint(v string) *CreateTunnelRouteShrinkRequest
	GetEndpoint() *string
	SetRegion(v string) *CreateTunnelRouteShrinkRequest
	GetRegion() *string
	SetType(v string) *CreateTunnelRouteShrinkRequest
	GetType() *string
	SetVSwitchIdsShrink(v string) *CreateTunnelRouteShrinkRequest
	GetVSwitchIdsShrink() *string
	SetVpcId(v string) *CreateTunnelRouteShrinkRequest
	GetVpcId() *string
	SetVpcTunnelId(v int64) *CreateTunnelRouteShrinkRequest
	GetVpcTunnelId() *int64
}

type CreateTunnelRouteShrinkRequest struct {
	// The description. It can be up to 512 characters in length.
	//
	// example:
	//
	// Production cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The cloud resource identifier. For ECS, ALB, NLB, CLB, and ENI, this is the instance ID, up to 128 characters in length. For OSS, this is the bucket name, up to 128 characters in length. For IpTarget, this is the destination IP address in the VPC, up to 64 characters in length. For VpcDomain, this is the domain name that can be parsed in the VPC. For RDS, this is the internal endpoint of ApsaraDB RDS, up to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The region where the cloud resource is located.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The cloud resource type.
	//
	// This parameter is required.
	//
	// example:
	//
	// ECS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The vSwitch IDs. For IpTarget, VpcDomain, and RDS, you must specify 1 to 8 vSwitch IDs, each 1 to 64 characters in length. For other types, you can only omit this parameter or pass an empty array.
	//
	// example:
	//
	// ["vsw-bp1xxxxxxxx"]
	VSwitchIdsShrink *string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty"`
	// The VPC ID. This parameter is required only when Type is set to IpTarget, VpcDomain, or RDS.
	//
	// example:
	//
	// vpc-bp1xxxxxxxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The VPC tunnel ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s CreateTunnelRouteShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTunnelRouteShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateTunnelRouteShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateTunnelRouteShrinkRequest) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateTunnelRouteShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateTunnelRouteShrinkRequest) GetType() *string {
	return s.Type
}

func (s *CreateTunnelRouteShrinkRequest) GetVSwitchIdsShrink() *string {
	return s.VSwitchIdsShrink
}

func (s *CreateTunnelRouteShrinkRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateTunnelRouteShrinkRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *CreateTunnelRouteShrinkRequest) SetDescription(v string) *CreateTunnelRouteShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetEndpoint(v string) *CreateTunnelRouteShrinkRequest {
	s.Endpoint = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetRegion(v string) *CreateTunnelRouteShrinkRequest {
	s.Region = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetType(v string) *CreateTunnelRouteShrinkRequest {
	s.Type = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetVSwitchIdsShrink(v string) *CreateTunnelRouteShrinkRequest {
	s.VSwitchIdsShrink = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetVpcId(v string) *CreateTunnelRouteShrinkRequest {
	s.VpcId = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) SetVpcTunnelId(v int64) *CreateTunnelRouteShrinkRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *CreateTunnelRouteShrinkRequest) Validate() error {
	return dara.Validate(s)
}
