// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeResourcesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataRedundancyType(v string) *DescribeResourcesShrinkRequest
	GetDataRedundancyType() *string
	SetFailedRuleTemplate(v string) *DescribeResourcesShrinkRequest
	GetFailedRuleTemplate() *string
	SetMaxResults(v int32) *DescribeResourcesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeResourcesShrinkRequest
	GetNextToken() *string
	SetResourceArn(v string) *DescribeResourcesShrinkRequest
	GetResourceArn() *string
	SetResourceCategoryId(v string) *DescribeResourcesShrinkRequest
	GetResourceCategoryId() *string
	SetResourceId(v string) *DescribeResourcesShrinkRequest
	GetResourceId() *string
	SetResourceOwnerIdsShrink(v string) *DescribeResourcesShrinkRequest
	GetResourceOwnerIdsShrink() *string
	SetResourceRegionId(v string) *DescribeResourcesShrinkRequest
	GetResourceRegionId() *string
	SetResourceType(v string) *DescribeResourcesShrinkRequest
	GetResourceType() *string
	SetSortBy(v string) *DescribeResourcesShrinkRequest
	GetSortBy() *string
	SetSortOrder(v string) *DescribeResourcesShrinkRequest
	GetSortOrder() *string
	SetStorageClass(v string) *DescribeResourcesShrinkRequest
	GetStorageClass() *string
}

type DescribeResourcesShrinkRequest struct {
	// The data redundancy type.
	//
	// example:
	//
	// LRS
	DataRedundancyType *string `json:"DataRedundancyType,omitempty" xml:"DataRedundancyType,omitempty"`
	// The filter for rules with failed scores.
	//
	// example:
	//
	// rule-000c***yc9
	FailedRuleTemplate *string `json:"FailedRuleTemplate,omitempty" xml:"FailedRuleTemplate,omitempty"`
	// The number of entries per page for a paged query. Maximum value: 100. Default value: If the value is not set or is less than 10, the default value is 10. If the value is greater than 100, the default value is 100.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. If there is a next page, this field has a return value. If this parameter returns data, a next page exists. Use the returned NextToken as a request parameter to obtain the next page of data. Repeat until the return value is Null, which indicates that all data has been retrieved.
	//
	// example:
	//
	// cae**********699
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The resource ARN. You can specify multiple resource ARNs separated by commas (,).
	//
	// example:
	//
	// acs:ecs:cn-hangzhou:123***7890:instance/i-123***7890
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The resource category ID. You can specify multiple resource category IDs separated by commas (,).
	//
	// example:
	//
	// rc-000***123
	ResourceCategoryId *string `json:"ResourceCategoryId,omitempty" xml:"ResourceCategoryId,omitempty"`
	// The resource ID. For example, if the resource to query is an instance, this parameter can be understood as the InstanceId.
	//
	// example:
	//
	// i-0003***110
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The list of resource owner IDs. This parameter is used in cross-account scenarios. If left empty, data of the current account is retrieved by default.
	//
	// example:
	//
	// [123***7890]
	ResourceOwnerIdsShrink *string `json:"ResourceOwnerIds,omitempty" xml:"ResourceOwnerIds,omitempty"`
	// The resource region ID.
	//
	// example:
	//
	// cn-hangzhou
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
	// The resource type.
	//
	// example:
	//
	// ACS::ECS::Instance
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The sort field.
	//
	// example:
	//
	// protectionScore
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The sort order. Valid values: ASC (ascending) and DESC (descending).
	//
	// example:
	//
	// ASC
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The storage class.
	//
	// example:
	//
	// ARCHIVE
	StorageClass *string `json:"StorageClass,omitempty" xml:"StorageClass,omitempty"`
}

func (s DescribeResourcesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeResourcesShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeResourcesShrinkRequest) GetDataRedundancyType() *string {
	return s.DataRedundancyType
}

func (s *DescribeResourcesShrinkRequest) GetFailedRuleTemplate() *string {
	return s.FailedRuleTemplate
}

func (s *DescribeResourcesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeResourcesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeResourcesShrinkRequest) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *DescribeResourcesShrinkRequest) GetResourceCategoryId() *string {
	return s.ResourceCategoryId
}

func (s *DescribeResourcesShrinkRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *DescribeResourcesShrinkRequest) GetResourceOwnerIdsShrink() *string {
	return s.ResourceOwnerIdsShrink
}

func (s *DescribeResourcesShrinkRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *DescribeResourcesShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeResourcesShrinkRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *DescribeResourcesShrinkRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeResourcesShrinkRequest) GetStorageClass() *string {
	return s.StorageClass
}

func (s *DescribeResourcesShrinkRequest) SetDataRedundancyType(v string) *DescribeResourcesShrinkRequest {
	s.DataRedundancyType = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetFailedRuleTemplate(v string) *DescribeResourcesShrinkRequest {
	s.FailedRuleTemplate = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetMaxResults(v int32) *DescribeResourcesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetNextToken(v string) *DescribeResourcesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceArn(v string) *DescribeResourcesShrinkRequest {
	s.ResourceArn = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceCategoryId(v string) *DescribeResourcesShrinkRequest {
	s.ResourceCategoryId = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceId(v string) *DescribeResourcesShrinkRequest {
	s.ResourceId = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceOwnerIdsShrink(v string) *DescribeResourcesShrinkRequest {
	s.ResourceOwnerIdsShrink = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceRegionId(v string) *DescribeResourcesShrinkRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetResourceType(v string) *DescribeResourcesShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetSortBy(v string) *DescribeResourcesShrinkRequest {
	s.SortBy = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetSortOrder(v string) *DescribeResourcesShrinkRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) SetStorageClass(v string) *DescribeResourcesShrinkRequest {
	s.StorageClass = &v
	return s
}

func (s *DescribeResourcesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
