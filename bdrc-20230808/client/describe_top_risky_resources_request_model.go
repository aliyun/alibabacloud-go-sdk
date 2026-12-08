// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTopRiskyResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceCategoryId(v string) *DescribeTopRiskyResourcesRequest
	GetResourceCategoryId() *string
	SetResourceOwnerIds(v []*int64) *DescribeTopRiskyResourcesRequest
	GetResourceOwnerIds() []*int64
	SetResourceType(v string) *DescribeTopRiskyResourcesRequest
	GetResourceType() *string
}

type DescribeTopRiskyResourcesRequest struct {
	// The resource category ID. Filters the computation results by the specified resource category. If this parameter is not specified, no filtering is applied. You can specify multiple resource category IDs separated by commas (,).
	//
	// example:
	//
	// rc-000***123
	ResourceCategoryId *string `json:"ResourceCategoryId,omitempty" xml:"ResourceCategoryId,omitempty"`
	// The list of resource owner IDs, used in cross-account unified management. Filters the computation results by the specified accounts. If this parameter is not specified, data of the current logon account is returned.
	ResourceOwnerIds []*int64 `json:"ResourceOwnerIds,omitempty" xml:"ResourceOwnerIds,omitempty" type:"Repeated"`
	// The resource type.
	//
	// example:
	//
	// ACS::ECS::Instance
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s DescribeTopRiskyResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopRiskyResourcesRequest) GoString() string {
	return s.String()
}

func (s *DescribeTopRiskyResourcesRequest) GetResourceCategoryId() *string {
	return s.ResourceCategoryId
}

func (s *DescribeTopRiskyResourcesRequest) GetResourceOwnerIds() []*int64 {
	return s.ResourceOwnerIds
}

func (s *DescribeTopRiskyResourcesRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DescribeTopRiskyResourcesRequest) SetResourceCategoryId(v string) *DescribeTopRiskyResourcesRequest {
	s.ResourceCategoryId = &v
	return s
}

func (s *DescribeTopRiskyResourcesRequest) SetResourceOwnerIds(v []*int64) *DescribeTopRiskyResourcesRequest {
	s.ResourceOwnerIds = v
	return s
}

func (s *DescribeTopRiskyResourcesRequest) SetResourceType(v string) *DescribeTopRiskyResourcesRequest {
	s.ResourceType = &v
	return s
}

func (s *DescribeTopRiskyResourcesRequest) Validate() error {
	return dara.Validate(s)
}
