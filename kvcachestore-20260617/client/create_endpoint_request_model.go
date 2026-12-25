// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEndpointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetArns(v []*CreateEndpointRequestArns) *CreateEndpointRequest
	GetArns() []*CreateEndpointRequestArns
	SetClientToken(v string) *CreateEndpointRequest
	GetClientToken() *string
	SetPoolId(v string) *CreateEndpointRequest
	GetPoolId() *string
	SetRegionId(v string) *CreateEndpointRequest
	GetRegionId() *string
	SetSecurityGroupIds(v []*string) *CreateEndpointRequest
	GetSecurityGroupIds() []*string
	SetVSwitchId(v string) *CreateEndpointRequest
	GetVSwitchId() *string
	SetVpcId(v string) *CreateEndpointRequest
	GetVpcId() *string
}

type CreateEndpointRequest struct {
	// The cross-account authorization role chain, which contains 2 to 5 elements. This parameter is required for cross-account access. For same-account access, leave this parameter empty to use the service-linked role (SLR). The target account is the AssumeRoleFor value at the end of the chain.
	Arns []*CreateEndpointRequestArns `json:"Arns,omitempty" xml:"Arns,omitempty" type:"Repeated"`
	// The client token used as an identifier for the request.
	//
	// example:
	//
	// YOUR_CLIENT_TOKEN
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The pool ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of security group IDs in your VPC. You can specify 1 to 16 security groups. These security groups are used to attach the endpoint elastic network interface controllers (NICs).
	//
	// This parameter is required.
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty" type:"Repeated"`
	// The ID of the vSwitch in your VPC. The vSwitch must belong to the specified VpcId, and its zone should match the zone ID of the pool. The endpoint elastic network interface (ENI) is created in this subnet.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-2vcd7v9tl76z7oghud1be
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The ID of the VPC where your compute instance resides. The user-side PrivateLink endpoint is created in this VPC.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-25j1ugcab
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateEndpointRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEndpointRequest) GoString() string {
	return s.String()
}

func (s *CreateEndpointRequest) GetArns() []*CreateEndpointRequestArns {
	return s.Arns
}

func (s *CreateEndpointRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateEndpointRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *CreateEndpointRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateEndpointRequest) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *CreateEndpointRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateEndpointRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateEndpointRequest) SetArns(v []*CreateEndpointRequestArns) *CreateEndpointRequest {
	s.Arns = v
	return s
}

func (s *CreateEndpointRequest) SetClientToken(v string) *CreateEndpointRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateEndpointRequest) SetPoolId(v string) *CreateEndpointRequest {
	s.PoolId = &v
	return s
}

func (s *CreateEndpointRequest) SetRegionId(v string) *CreateEndpointRequest {
	s.RegionId = &v
	return s
}

func (s *CreateEndpointRequest) SetSecurityGroupIds(v []*string) *CreateEndpointRequest {
	s.SecurityGroupIds = v
	return s
}

func (s *CreateEndpointRequest) SetVSwitchId(v string) *CreateEndpointRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateEndpointRequest) SetVpcId(v string) *CreateEndpointRequest {
	s.VpcId = &v
	return s
}

func (s *CreateEndpointRequest) Validate() error {
	if s.Arns != nil {
		for _, item := range s.Arns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateEndpointRequestArns struct {
	// The target UID for role assumption. It must match the UID in the RoleArn. The first element in the chain must equal the requester\"s UID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1120678159775212
	AssumeRoleFor *string `json:"AssumeRoleFor,omitempty" xml:"AssumeRoleFor,omitempty"`
	// The ARN of the RAM role. Format: acs:ram::{uid}:role/{roleName}.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1120678159775212:role/kvcachestore-vscreader
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// The role type. The first element in the chain is service, and the remaining elements are user.
	//
	// This parameter is required.
	//
	// example:
	//
	// service
	RoleType *string `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
}

func (s CreateEndpointRequestArns) String() string {
	return dara.Prettify(s)
}

func (s CreateEndpointRequestArns) GoString() string {
	return s.String()
}

func (s *CreateEndpointRequestArns) GetAssumeRoleFor() *string {
	return s.AssumeRoleFor
}

func (s *CreateEndpointRequestArns) GetRoleArn() *string {
	return s.RoleArn
}

func (s *CreateEndpointRequestArns) GetRoleType() *string {
	return s.RoleType
}

func (s *CreateEndpointRequestArns) SetAssumeRoleFor(v string) *CreateEndpointRequestArns {
	s.AssumeRoleFor = &v
	return s
}

func (s *CreateEndpointRequestArns) SetRoleArn(v string) *CreateEndpointRequestArns {
	s.RoleArn = &v
	return s
}

func (s *CreateEndpointRequestArns) SetRoleType(v string) *CreateEndpointRequestArns {
	s.RoleType = &v
	return s
}

func (s *CreateEndpointRequestArns) Validate() error {
	return dara.Validate(s)
}
