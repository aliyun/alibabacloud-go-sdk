// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRulesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeRulesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeRulesShrinkRequest
	GetNextToken() *string
	SetResourceCategoryId(v string) *DescribeRulesShrinkRequest
	GetResourceCategoryId() *string
	SetResourceOwnerIdsShrink(v string) *DescribeRulesShrinkRequest
	GetResourceOwnerIdsShrink() *string
	SetResourceRegionId(v string) *DescribeRulesShrinkRequest
	GetResourceRegionId() *string
	SetResourceType(v string) *DescribeRulesShrinkRequest
	GetResourceType() *string
}

type DescribeRulesShrinkRequest struct {
	// The maximum number of entries per page for a paged query. Maximum value: 50. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Valid values: If NextToken is empty, no next query exists. If NextToken is returned, the value indicates the token for the next query.
	//
	// example:
	//
	// cae**********699
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The resource category ID. Filters the resource calculation results by the specified resource category. If this parameter is not specified, no filtering is applied. You can specify multiple resource category IDs separated by commas (,).
	//
	// example:
	//
	// rc-000***123
	ResourceCategoryId *string `json:"ResourceCategoryId,omitempty" xml:"ResourceCategoryId,omitempty"`
	// The list of resource owner IDs, used in cross-account unified management. Filters the resource calculation results by the specified accounts. If this parameter is not specified, data of the current logon account is returned.
	ResourceOwnerIdsShrink *string `json:"ResourceOwnerIds,omitempty" xml:"ResourceOwnerIds,omitempty"`
	// The region ID of the resource. Filters the resource calculation results by the specified region. If this parameter is not specified, no filtering is applied. You can specify multiple region IDs separated by commas (,).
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
}

func (s DescribeRulesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRulesShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeRulesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeRulesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeRulesShrinkRequest) GetResourceCategoryId() *string {
	return s.ResourceCategoryId
}

func (s *DescribeRulesShrinkRequest) GetResourceOwnerIdsShrink() *string {
	return s.ResourceOwnerIdsShrink
}

func (s *DescribeRulesShrinkRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *DescribeRulesShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeRulesShrinkRequest) SetMaxResults(v int32) *DescribeRulesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeRulesShrinkRequest) SetNextToken(v string) *DescribeRulesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeRulesShrinkRequest) SetResourceCategoryId(v string) *DescribeRulesShrinkRequest {
	s.ResourceCategoryId = &v
	return s
}

func (s *DescribeRulesShrinkRequest) SetResourceOwnerIdsShrink(v string) *DescribeRulesShrinkRequest {
	s.ResourceOwnerIdsShrink = &v
	return s
}

func (s *DescribeRulesShrinkRequest) SetResourceRegionId(v string) *DescribeRulesShrinkRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *DescribeRulesShrinkRequest) SetResourceType(v string) *DescribeRulesShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *DescribeRulesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
