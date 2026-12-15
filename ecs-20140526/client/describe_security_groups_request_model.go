// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *DescribeSecurityGroupsRequest
	GetDryRun() *bool
	SetFuzzyQuery(v bool) *DescribeSecurityGroupsRequest
	GetFuzzyQuery() *bool
	SetIsQueryEcsCount(v bool) *DescribeSecurityGroupsRequest
	GetIsQueryEcsCount() *bool
	SetMaxResults(v int32) *DescribeSecurityGroupsRequest
	GetMaxResults() *int32
	SetNetworkType(v string) *DescribeSecurityGroupsRequest
	GetNetworkType() *string
	SetNextToken(v string) *DescribeSecurityGroupsRequest
	GetNextToken() *string
	SetOwnerAccount(v string) *DescribeSecurityGroupsRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DescribeSecurityGroupsRequest
	GetOwnerId() *int64
	SetPageNumber(v int32) *DescribeSecurityGroupsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSecurityGroupsRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeSecurityGroupsRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *DescribeSecurityGroupsRequest
	GetResourceGroupId() *string
	SetResourceOwnerAccount(v string) *DescribeSecurityGroupsRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DescribeSecurityGroupsRequest
	GetResourceOwnerId() *int64
	SetSecurityGroupId(v string) *DescribeSecurityGroupsRequest
	GetSecurityGroupId() *string
	SetSecurityGroupIds(v string) *DescribeSecurityGroupsRequest
	GetSecurityGroupIds() *string
	SetSecurityGroupName(v string) *DescribeSecurityGroupsRequest
	GetSecurityGroupName() *string
	SetSecurityGroupType(v string) *DescribeSecurityGroupsRequest
	GetSecurityGroupType() *string
	SetServiceManaged(v bool) *DescribeSecurityGroupsRequest
	GetServiceManaged() *bool
	SetTag(v []*DescribeSecurityGroupsRequestTag) *DescribeSecurityGroupsRequest
	GetTag() []*DescribeSecurityGroupsRequestTag
	SetVpcId(v string) *DescribeSecurityGroupsRequest
	GetVpcId() *string
}

type DescribeSecurityGroupsRequest struct {
	// Specifies whether to only perform a dry run for this request. Valid values:
	//
	//
	//
	// - true: Sends a check request and does not query resources. The check items include whether the AccessKey pair is valid, the authorization of the Resource Access Management (RAM) user, and whether required parameters are specified. If the request fails the dry run, an error is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - false: Sends a Normal request. If the request passes the check, a 2XX HTTP status code is returned and resources are queried.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// null
	FuzzyQuery *bool `json:"FuzzyQuery,omitempty" xml:"FuzzyQuery,omitempty"`
	// **[Deprecated]*	- Specifies whether to query the capacity information of the security group. If you set this parameter to True, the EcsCount and AvailableInstanceAmount parameters in the response are valid.
	//
	// example:
	//
	// null
	IsQueryEcsCount *bool `json:"IsQueryEcsCount,omitempty" xml:"IsQueryEcsCount,omitempty"`
	// The maximum number of entries per page for a paged query. If you specify this parameter, the query is performed by using the combination of the MaxResults and NextToken parameters.
	//
	// Maximum value: 100.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The network type of the security group. Valid values:
	//
	// - vpc: VPC
	//
	// - classic: classic network. The classic network feature is discontinued. For more information, see [Discontinuation notice](https://help.aliyun.com/document_detail/2833134.html).
	//
	// example:
	//
	// vpc
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The pagination token. Set the value to the NextToken value returned from the previous call. You do not need to specify this parameter when you call this operation for the first time.
	//
	// example:
	//
	// e71d8a535bd9cc11
	NextToken    *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// **[Deprecated]*	- This parameter will be offline soon. We recommend that you use NextToken and MaxResults for paging and paged query operations.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// **[Deprecated]*	- This parameter will be offline soon. We recommend that you use NextToken and MaxResults for paging and paged query operations.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) operation to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group to which the security group belongs. When you use this parameter to filter resources, the resource count cannot exceed 1,000. You can invoke the [ListResourceGroups](https://help.aliyun.com/document_detail/158855.html) operation to query the resource group list.
	//
	// > Filtering by the default resource group is not supported.
	//
	// example:
	//
	// rg-bp67acfmxazb4p****
	ResourceGroupId      *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-bp67acfmxazb4p****
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The IDs of the security groups. You can specify up to 100 security group IDs at a time. Separate multiple IDs with commas (,). The value must be a JSON array.
	//
	// example:
	//
	// ["sg-bp67acfmxazb4p****", "sg-bp67acfmxazb4p****", "sg-bp67acfmxazb4p****",....]
	SecurityGroupIds *string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty"`
	// The name of the security group.
	//
	// example:
	//
	// SGTestName
	SecurityGroupName *string `json:"SecurityGroupName,omitempty" xml:"SecurityGroupName,omitempty"`
	// The security group type. Valid values:
	//
	// - normal: basic security group
	//
	// - enterprise: advanced security group
	//
	// > If you do not specify this parameter, security groups of all types are queried.
	//
	// example:
	//
	// normal
	SecurityGroupType *string `json:"SecurityGroupType,omitempty" xml:"SecurityGroupType,omitempty"`
	// Specifies whether the security group is a managed security group. Valid values:
	//
	// - true: The security group is a managed security group.
	//
	// - false: The security group is not a managed security group.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// false
	ServiceManaged *bool `json:"ServiceManaged,omitempty" xml:"ServiceManaged,omitempty"`
	// The tags.
	Tag []*DescribeSecurityGroupsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the virtual private cloud (VPC) to which the security group belongs.
	//
	// example:
	//
	// vpc-bp67acfmxazb4p****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DescribeSecurityGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DescribeSecurityGroupsRequest) GetFuzzyQuery() *bool {
	return s.FuzzyQuery
}

func (s *DescribeSecurityGroupsRequest) GetIsQueryEcsCount() *bool {
	return s.IsQueryEcsCount
}

func (s *DescribeSecurityGroupsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSecurityGroupsRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *DescribeSecurityGroupsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSecurityGroupsRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DescribeSecurityGroupsRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DescribeSecurityGroupsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSecurityGroupsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSecurityGroupsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSecurityGroupsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeSecurityGroupsRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DescribeSecurityGroupsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeSecurityGroupsRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *DescribeSecurityGroupsRequest) GetSecurityGroupIds() *string {
	return s.SecurityGroupIds
}

func (s *DescribeSecurityGroupsRequest) GetSecurityGroupName() *string {
	return s.SecurityGroupName
}

func (s *DescribeSecurityGroupsRequest) GetSecurityGroupType() *string {
	return s.SecurityGroupType
}

func (s *DescribeSecurityGroupsRequest) GetServiceManaged() *bool {
	return s.ServiceManaged
}

func (s *DescribeSecurityGroupsRequest) GetTag() []*DescribeSecurityGroupsRequestTag {
	return s.Tag
}

func (s *DescribeSecurityGroupsRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeSecurityGroupsRequest) SetDryRun(v bool) *DescribeSecurityGroupsRequest {
	s.DryRun = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetFuzzyQuery(v bool) *DescribeSecurityGroupsRequest {
	s.FuzzyQuery = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetIsQueryEcsCount(v bool) *DescribeSecurityGroupsRequest {
	s.IsQueryEcsCount = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetMaxResults(v int32) *DescribeSecurityGroupsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetNetworkType(v string) *DescribeSecurityGroupsRequest {
	s.NetworkType = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetNextToken(v string) *DescribeSecurityGroupsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetOwnerAccount(v string) *DescribeSecurityGroupsRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetOwnerId(v int64) *DescribeSecurityGroupsRequest {
	s.OwnerId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetPageNumber(v int32) *DescribeSecurityGroupsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetPageSize(v int32) *DescribeSecurityGroupsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetRegionId(v string) *DescribeSecurityGroupsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetResourceGroupId(v string) *DescribeSecurityGroupsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetResourceOwnerAccount(v string) *DescribeSecurityGroupsRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetResourceOwnerId(v int64) *DescribeSecurityGroupsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetSecurityGroupId(v string) *DescribeSecurityGroupsRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetSecurityGroupIds(v string) *DescribeSecurityGroupsRequest {
	s.SecurityGroupIds = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetSecurityGroupName(v string) *DescribeSecurityGroupsRequest {
	s.SecurityGroupName = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetSecurityGroupType(v string) *DescribeSecurityGroupsRequest {
	s.SecurityGroupType = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetServiceManaged(v bool) *DescribeSecurityGroupsRequest {
	s.ServiceManaged = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetTag(v []*DescribeSecurityGroupsRequestTag) *DescribeSecurityGroupsRequest {
	s.Tag = v
	return s
}

func (s *DescribeSecurityGroupsRequest) SetVpcId(v string) *DescribeSecurityGroupsRequest {
	s.VpcId = &v
	return s
}

func (s *DescribeSecurityGroupsRequest) Validate() error {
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

type DescribeSecurityGroupsRequestTag struct {
	// The tag key of the security group. Valid values of N: 1 to 20.
	//
	// If you use a single tag to filter resources, the resource count returned cannot exceed 1,000. If you use multiple tags to filter resources, the resource count of resources that are attached with multiple tags cannot exceed 1,000. If the resource count exceeds 1,000, use the [ListTagResources](https://help.aliyun.com/document_detail/110425.html) operation to query the resources.
	//
	// example:
	//
	// TestKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the security group. Valid values of N: 1 to 20.
	//
	// example:
	//
	// TestValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeSecurityGroupsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupsRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupsRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeSecurityGroupsRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeSecurityGroupsRequestTag) SetKey(v string) *DescribeSecurityGroupsRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeSecurityGroupsRequestTag) SetValue(v string) *DescribeSecurityGroupsRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeSecurityGroupsRequestTag) Validate() error {
	return dara.Validate(s)
}
