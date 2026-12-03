// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTunnelRouteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateTunnelRouteRequest
	GetDescription() *string
	SetEndpoint(v string) *CreateTunnelRouteRequest
	GetEndpoint() *string
	SetRegion(v string) *CreateTunnelRouteRequest
	GetRegion() *string
	SetType(v string) *CreateTunnelRouteRequest
	GetType() *string
	SetVSwitchIds(v []*string) *CreateTunnelRouteRequest
	GetVSwitchIds() []*string
	SetVpcId(v string) *CreateTunnelRouteRequest
	GetVpcId() *string
	SetVpcTunnelId(v int64) *CreateTunnelRouteRequest
	GetVpcTunnelId() *int64
}

type CreateTunnelRouteRequest struct {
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
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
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

func (s CreateTunnelRouteRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTunnelRouteRequest) GoString() string {
	return s.String()
}

func (s *CreateTunnelRouteRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateTunnelRouteRequest) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateTunnelRouteRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateTunnelRouteRequest) GetType() *string {
	return s.Type
}

func (s *CreateTunnelRouteRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateTunnelRouteRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateTunnelRouteRequest) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *CreateTunnelRouteRequest) SetDescription(v string) *CreateTunnelRouteRequest {
	s.Description = &v
	return s
}

func (s *CreateTunnelRouteRequest) SetEndpoint(v string) *CreateTunnelRouteRequest {
	s.Endpoint = &v
	return s
}

func (s *CreateTunnelRouteRequest) SetRegion(v string) *CreateTunnelRouteRequest {
	s.Region = &v
	return s
}

func (s *CreateTunnelRouteRequest) SetType(v string) *CreateTunnelRouteRequest {
	s.Type = &v
	return s
}

func (s *CreateTunnelRouteRequest) SetVSwitchIds(v []*string) *CreateTunnelRouteRequest {
	s.VSwitchIds = v
	return s
}

func (s *CreateTunnelRouteRequest) SetVpcId(v string) *CreateTunnelRouteRequest {
	s.VpcId = &v
	return s
}

func (s *CreateTunnelRouteRequest) SetVpcTunnelId(v int64) *CreateTunnelRouteRequest {
	s.VpcTunnelId = &v
	return s
}

func (s *CreateTunnelRouteRequest) Validate() error {
	return dara.Validate(s)
}
