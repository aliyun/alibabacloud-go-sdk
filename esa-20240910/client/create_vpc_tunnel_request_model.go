// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcTunnelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateVpcTunnelRequest
	GetDescription() *string
	SetName(v string) *CreateVpcTunnelRequest
	GetName() *string
	SetRoutes(v []*CreateVpcTunnelRequestRoutes) *CreateVpcTunnelRequest
	GetRoutes() []*CreateVpcTunnelRequestRoutes
}

type CreateVpcTunnelRequest struct {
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
	Routes []*CreateVpcTunnelRequestRoutes `json:"Routes,omitempty" xml:"Routes,omitempty" type:"Repeated"`
}

func (s CreateVpcTunnelRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcTunnelRequest) GoString() string {
	return s.String()
}

func (s *CreateVpcTunnelRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateVpcTunnelRequest) GetName() *string {
	return s.Name
}

func (s *CreateVpcTunnelRequest) GetRoutes() []*CreateVpcTunnelRequestRoutes {
	return s.Routes
}

func (s *CreateVpcTunnelRequest) SetDescription(v string) *CreateVpcTunnelRequest {
	s.Description = &v
	return s
}

func (s *CreateVpcTunnelRequest) SetName(v string) *CreateVpcTunnelRequest {
	s.Name = &v
	return s
}

func (s *CreateVpcTunnelRequest) SetRoutes(v []*CreateVpcTunnelRequestRoutes) *CreateVpcTunnelRequest {
	s.Routes = v
	return s
}

func (s *CreateVpcTunnelRequest) Validate() error {
	if s.Routes != nil {
		for _, item := range s.Routes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateVpcTunnelRequestRoutes struct {
	// The description. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Production cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The identifier of the cloud resource. For ECS, ALB, NLB, CLB, and ENI, specify the instance ID, which can be up to 128 characters in length. For OSS, specify the bucket name, which can be up to 128 characters in length. For IpTarget, specify the destination IP address in the VPC, which can be up to 64 characters in length. For VpcDomain, specify the resolvable domain name in the VPC. For RDS, specify the internal network endpoint of ApsaraDB RDS, which can be up to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1xxxxxxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The region where the cloud resource resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The type of the cloud resource.
	//
	// This parameter is required.
	//
	// example:
	//
	// ECS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The list of vSwitch IDs. For IpTarget, VpcDomain, and RDS, you must specify 1 to 8 vSwitch IDs, each 1 to 64 characters in length. For other types, you can only omit this parameter or pass an empty array.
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
}

func (s CreateVpcTunnelRequestRoutes) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcTunnelRequestRoutes) GoString() string {
	return s.String()
}

func (s *CreateVpcTunnelRequestRoutes) GetDescription() *string {
	return s.Description
}

func (s *CreateVpcTunnelRequestRoutes) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateVpcTunnelRequestRoutes) GetRegion() *string {
	return s.Region
}

func (s *CreateVpcTunnelRequestRoutes) GetType() *string {
	return s.Type
}

func (s *CreateVpcTunnelRequestRoutes) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateVpcTunnelRequestRoutes) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateVpcTunnelRequestRoutes) SetDescription(v string) *CreateVpcTunnelRequestRoutes {
	s.Description = &v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) SetEndpoint(v string) *CreateVpcTunnelRequestRoutes {
	s.Endpoint = &v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) SetRegion(v string) *CreateVpcTunnelRequestRoutes {
	s.Region = &v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) SetType(v string) *CreateVpcTunnelRequestRoutes {
	s.Type = &v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) SetVSwitchIds(v []*string) *CreateVpcTunnelRequestRoutes {
	s.VSwitchIds = v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) SetVpcId(v string) *CreateVpcTunnelRequestRoutes {
	s.VpcId = &v
	return s
}

func (s *CreateVpcTunnelRequestRoutes) Validate() error {
	return dara.Validate(s)
}
