// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRouteTargetGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ListRouteTargetGroupsRequest
	GetClientToken() *string
	SetIpVersion(v string) *ListRouteTargetGroupsRequest
	GetIpVersion() *string
	SetMaxResults(v int32) *ListRouteTargetGroupsRequest
	GetMaxResults() *int32
	SetMemberId(v string) *ListRouteTargetGroupsRequest
	GetMemberId() *string
	SetNextToken(v string) *ListRouteTargetGroupsRequest
	GetNextToken() *string
	SetRegionId(v string) *ListRouteTargetGroupsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ListRouteTargetGroupsRequest
	GetResourceGroupId() *string
	SetRouteTargetGroupIds(v []*string) *ListRouteTargetGroupsRequest
	GetRouteTargetGroupIds() []*string
	SetTag(v []*ListRouteTargetGroupsRequestTag) *ListRouteTargetGroupsRequest
	GetTag() []*ListRouteTargetGroupsRequestTag
	SetVpcId(v string) *ListRouteTargetGroupsRequest
	GetVpcId() *string
}

type ListRouteTargetGroupsRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, and you must ensure that the value is unique among different requests. The client token can contain only ASCII characters. Note: If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is unique.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The IP version.
	//
	// example:
	//
	// IPv4
	IpVersion *string `json:"IpVersion,omitempty" xml:"IpVersion,omitempty"`
	// The number of entries per page. Valid values: **1*	- to **50**. Default value: **50**.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The ID of the member instance in the route target group.
	//
	// Filters route target groups that contain the specified member instance ID.
	//
	// example:
	//
	// ep-xxxx
	MemberId *string `json:"MemberId,omitempty" xml:"MemberId,omitempty"`
	// The token for the next query. If this is the first query or no subsequent query is required, leave this parameter empty. If a subsequent query is required, set this parameter to the NextToken value returned from the previous API call.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID of the VPC to which the route target group belongs. You can call the DescribeRegions operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group. For more information about resource groups, see What is a resource group?
	//
	// example:
	//
	// rg-acfmxazdjdhd****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The IDs of the route target groups.
	//
	// You can specify up to 50 instance IDs in a single query.
	RouteTargetGroupIds []*string `json:"RouteTargetGroupIds,omitempty" xml:"RouteTargetGroupIds,omitempty" type:"Repeated"`
	// The list of tags.
	Tag []*ListRouteTargetGroupsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the VPC to which the route target group belongs.
	//
	// example:
	//
	// vpc-xxxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListRouteTargetGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRouteTargetGroupsRequest) GoString() string {
	return s.String()
}

func (s *ListRouteTargetGroupsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ListRouteTargetGroupsRequest) GetIpVersion() *string {
	return s.IpVersion
}

func (s *ListRouteTargetGroupsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListRouteTargetGroupsRequest) GetMemberId() *string {
	return s.MemberId
}

func (s *ListRouteTargetGroupsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListRouteTargetGroupsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListRouteTargetGroupsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListRouteTargetGroupsRequest) GetRouteTargetGroupIds() []*string {
	return s.RouteTargetGroupIds
}

func (s *ListRouteTargetGroupsRequest) GetTag() []*ListRouteTargetGroupsRequestTag {
	return s.Tag
}

func (s *ListRouteTargetGroupsRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ListRouteTargetGroupsRequest) SetClientToken(v string) *ListRouteTargetGroupsRequest {
	s.ClientToken = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetIpVersion(v string) *ListRouteTargetGroupsRequest {
	s.IpVersion = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetMaxResults(v int32) *ListRouteTargetGroupsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetMemberId(v string) *ListRouteTargetGroupsRequest {
	s.MemberId = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetNextToken(v string) *ListRouteTargetGroupsRequest {
	s.NextToken = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetRegionId(v string) *ListRouteTargetGroupsRequest {
	s.RegionId = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetResourceGroupId(v string) *ListRouteTargetGroupsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetRouteTargetGroupIds(v []*string) *ListRouteTargetGroupsRequest {
	s.RouteTargetGroupIds = v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetTag(v []*ListRouteTargetGroupsRequestTag) *ListRouteTargetGroupsRequest {
	s.Tag = v
	return s
}

func (s *ListRouteTargetGroupsRequest) SetVpcId(v string) *ListRouteTargetGroupsRequest {
	s.VpcId = &v
	return s
}

func (s *ListRouteTargetGroupsRequest) Validate() error {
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

type ListRouteTargetGroupsRequestTag struct {
	// The tag key of the resource. You can specify up to 20 tag keys. If you specify this parameter, you cannot specify an empty string.
	//
	// A tag key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceJoshua
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the resource. You can specify up to 20 tag values. If you specify this parameter, you can specify an empty string.
	//
	// A tag value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// FinanceJoshua
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListRouteTargetGroupsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s ListRouteTargetGroupsRequestTag) GoString() string {
	return s.String()
}

func (s *ListRouteTargetGroupsRequestTag) GetKey() *string {
	return s.Key
}

func (s *ListRouteTargetGroupsRequestTag) GetValue() *string {
	return s.Value
}

func (s *ListRouteTargetGroupsRequestTag) SetKey(v string) *ListRouteTargetGroupsRequestTag {
	s.Key = &v
	return s
}

func (s *ListRouteTargetGroupsRequestTag) SetValue(v string) *ListRouteTargetGroupsRequestTag {
	s.Value = &v
	return s
}

func (s *ListRouteTargetGroupsRequestTag) Validate() error {
	return dara.Validate(s)
}
