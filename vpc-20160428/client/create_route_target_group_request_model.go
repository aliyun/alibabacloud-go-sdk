// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRouteTargetGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateRouteTargetGroupRequest
	GetClientToken() *string
	SetConfigMode(v string) *CreateRouteTargetGroupRequest
	GetConfigMode() *string
	SetDryRun(v bool) *CreateRouteTargetGroupRequest
	GetDryRun() *bool
	SetIpVersion(v string) *CreateRouteTargetGroupRequest
	GetIpVersion() *string
	SetRegionId(v string) *CreateRouteTargetGroupRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateRouteTargetGroupRequest
	GetResourceGroupId() *string
	SetRouteTargetGroupDescription(v string) *CreateRouteTargetGroupRequest
	GetRouteTargetGroupDescription() *string
	SetRouteTargetGroupName(v string) *CreateRouteTargetGroupRequest
	GetRouteTargetGroupName() *string
	SetRouteTargetMemberList(v []*CreateRouteTargetGroupRequestRouteTargetMemberList) *CreateRouteTargetGroupRequest
	GetRouteTargetMemberList() []*CreateRouteTargetGroupRequestRouteTargetMemberList
	SetTag(v []*CreateRouteTargetGroupRequestTag) *CreateRouteTargetGroupRequest
	GetTag() []*CreateRouteTargetGroupRequestTag
	SetVpcId(v string) *CreateRouteTargetGroupRequest
	GetVpcId() *string
}

type CreateRouteTargetGroupRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can only contain ASCII characters. Note: If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is different.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe6****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The configuration mode of the route target group. Valid values:
	//
	// - **Active-Standby**: Active/standby mode.
	//
	// This parameter is required.
	//
	// example:
	//
	// Active-Standby
	ConfigMode *string `json:"ConfigMode,omitempty" xml:"ConfigMode,omitempty"`
	// Specifies whether to perform a dry run without executing the operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The IP version.
	//
	// example:
	//
	// IPv4
	IpVersion *string `json:"IpVersion,omitempty" xml:"IpVersion,omitempty"`
	// The region ID of the route target group. You can call the DescribeRegions operation to obtain the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// For more information about resource groups, see [What is a resource group?](https://help.aliyun.com/document_detail/2381067.html).
	//
	// example:
	//
	// rg-acfmxazffggds****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The description of the route target group.
	//
	// The description must be 1 to 256 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// myRouteTargetGroupDescription
	RouteTargetGroupDescription *string `json:"RouteTargetGroupDescription,omitempty" xml:"RouteTargetGroupDescription,omitempty"`
	// The name of the route target group.
	//
	// The name must be 1 to 128 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// myRouteTargetGroupName
	RouteTargetGroupName *string `json:"RouteTargetGroupName,omitempty" xml:"RouteTargetGroupName,omitempty"`
	// The list of members in the route target group.
	//
	// In active/standby mode, the following limits apply to the members of the route target group:
	//
	// 1. The number of members in the route target group must be 2.
	//
	// 2. The members of the route target group must belong to different zones.
	//
	// This parameter is required.
	RouteTargetMemberList []*CreateRouteTargetGroupRequestRouteTargetMemberList `json:"RouteTargetMemberList,omitempty" xml:"RouteTargetMemberList,omitempty" type:"Repeated"`
	// The tags of the resource.
	Tag []*CreateRouteTargetGroupRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the VPC to which the route target group belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-xxxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateRouteTargetGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRouteTargetGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateRouteTargetGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateRouteTargetGroupRequest) GetConfigMode() *string {
	return s.ConfigMode
}

func (s *CreateRouteTargetGroupRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateRouteTargetGroupRequest) GetIpVersion() *string {
	return s.IpVersion
}

func (s *CreateRouteTargetGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateRouteTargetGroupRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateRouteTargetGroupRequest) GetRouteTargetGroupDescription() *string {
	return s.RouteTargetGroupDescription
}

func (s *CreateRouteTargetGroupRequest) GetRouteTargetGroupName() *string {
	return s.RouteTargetGroupName
}

func (s *CreateRouteTargetGroupRequest) GetRouteTargetMemberList() []*CreateRouteTargetGroupRequestRouteTargetMemberList {
	return s.RouteTargetMemberList
}

func (s *CreateRouteTargetGroupRequest) GetTag() []*CreateRouteTargetGroupRequestTag {
	return s.Tag
}

func (s *CreateRouteTargetGroupRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateRouteTargetGroupRequest) SetClientToken(v string) *CreateRouteTargetGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetConfigMode(v string) *CreateRouteTargetGroupRequest {
	s.ConfigMode = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetDryRun(v bool) *CreateRouteTargetGroupRequest {
	s.DryRun = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetIpVersion(v string) *CreateRouteTargetGroupRequest {
	s.IpVersion = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetRegionId(v string) *CreateRouteTargetGroupRequest {
	s.RegionId = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetResourceGroupId(v string) *CreateRouteTargetGroupRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetRouteTargetGroupDescription(v string) *CreateRouteTargetGroupRequest {
	s.RouteTargetGroupDescription = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetRouteTargetGroupName(v string) *CreateRouteTargetGroupRequest {
	s.RouteTargetGroupName = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetRouteTargetMemberList(v []*CreateRouteTargetGroupRequestRouteTargetMemberList) *CreateRouteTargetGroupRequest {
	s.RouteTargetMemberList = v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetTag(v []*CreateRouteTargetGroupRequestTag) *CreateRouteTargetGroupRequest {
	s.Tag = v
	return s
}

func (s *CreateRouteTargetGroupRequest) SetVpcId(v string) *CreateRouteTargetGroupRequest {
	s.VpcId = &v
	return s
}

func (s *CreateRouteTargetGroupRequest) Validate() error {
	if s.RouteTargetMemberList != nil {
		for _, item := range s.RouteTargetMemberList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateRouteTargetGroupRequestRouteTargetMemberList struct {
	// The instance ID of the member in the routing target group.
	//
	// This parameter is required.
	//
	// example:
	//
	// ep-xxxx
	MemberId *string `json:"MemberId,omitempty" xml:"MemberId,omitempty"`
	// The type of the member in the route target group.
	//
	// Supported types:
	//
	// - **GatewayLoadBalancerEndpoint**
	//
	// In active/standby mode, all members in the route target group must be of the same type.
	//
	// This parameter is required.
	//
	// example:
	//
	// GatewayLoadBalancerEndpoint
	MemberType *string `json:"MemberType,omitempty" xml:"MemberType,omitempty"`
	// The weight of the member in the route target group. Valid values:
	//
	// - **100**: The member is the primary instance.
	//
	// - **0**: The member is the secondary instance.
	//
	// The weight can only be set during creation and cannot be modified.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s CreateRouteTargetGroupRequestRouteTargetMemberList) String() string {
	return dara.Prettify(s)
}

func (s CreateRouteTargetGroupRequestRouteTargetMemberList) GoString() string {
	return s.String()
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) GetMemberId() *string {
	return s.MemberId
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) GetMemberType() *string {
	return s.MemberType
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) GetWeight() *int32 {
	return s.Weight
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) SetMemberId(v string) *CreateRouteTargetGroupRequestRouteTargetMemberList {
	s.MemberId = &v
	return s
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) SetMemberType(v string) *CreateRouteTargetGroupRequestRouteTargetMemberList {
	s.MemberType = &v
	return s
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) SetWeight(v int32) *CreateRouteTargetGroupRequestRouteTargetMemberList {
	s.Weight = &v
	return s
}

func (s *CreateRouteTargetGroupRequestRouteTargetMemberList) Validate() error {
	return dara.Validate(s)
}

type CreateRouteTargetGroupRequestTag struct {
	// The tag key of the resource. You can specify up to 20 tag keys. If you specify this parameter, you cannot enter an empty string.
	//
	// A tag key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceDept
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. You can specify up to 20 tag values. If you specify this parameter, you can enter an empty string.
	//
	// A tag value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRouteTargetGroupRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateRouteTargetGroupRequestTag) GoString() string {
	return s.String()
}

func (s *CreateRouteTargetGroupRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateRouteTargetGroupRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateRouteTargetGroupRequestTag) SetKey(v string) *CreateRouteTargetGroupRequestTag {
	s.Key = &v
	return s
}

func (s *CreateRouteTargetGroupRequestTag) SetValue(v string) *CreateRouteTargetGroupRequestTag {
	s.Value = &v
	return s
}

func (s *CreateRouteTargetGroupRequestTag) Validate() error {
	return dara.Validate(s)
}
