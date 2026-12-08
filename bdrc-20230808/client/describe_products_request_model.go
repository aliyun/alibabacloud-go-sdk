// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProductsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProductType(v string) *DescribeProductsRequest
	GetProductType() *string
	SetResourceCategoryId(v string) *DescribeProductsRequest
	GetResourceCategoryId() *string
	SetResourceOwnerIds(v []*int64) *DescribeProductsRequest
	GetResourceOwnerIds() []*int64
	SetResourceRegionId(v string) *DescribeProductsRequest
	GetResourceRegionId() *string
}

type DescribeProductsRequest struct {
	// The product to which the resource belongs. Filters the resource calculation results by the specified product. If this parameter is not specified, no filtering is applied.
	//
	// example:
	//
	// oss
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The resource category ID. Filters the resource calculation results by the specified resource category. If this parameter is not specified, no filtering is applied. Separate multiple resource category IDs with commas (,).
	//
	// example:
	//
	// rc-000***123
	ResourceCategoryId *string `json:"ResourceCategoryId,omitempty" xml:"ResourceCategoryId,omitempty"`
	// The list of resource owner IDs, used in cross-account unified management. Filters the resource calculation results by the specified accounts. If this parameter is not specified, data of the current logon account is returned.
	//
	// example:
	//
	// [123***7890]
	ResourceOwnerIds []*int64 `json:"ResourceOwnerIds,omitempty" xml:"ResourceOwnerIds,omitempty" type:"Repeated"`
	// The region ID where the resource resides. Filters the resource calculation results by the specified region. If this parameter is not specified, no filtering is applied. Separate multiple region IDs with commas (,).
	//
	// example:
	//
	// cn-shanghai
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
}

func (s DescribeProductsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductsRequest) GoString() string {
	return s.String()
}

func (s *DescribeProductsRequest) GetProductType() *string {
	return s.ProductType
}

func (s *DescribeProductsRequest) GetResourceCategoryId() *string {
	return s.ResourceCategoryId
}

func (s *DescribeProductsRequest) GetResourceOwnerIds() []*int64 {
	return s.ResourceOwnerIds
}

func (s *DescribeProductsRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *DescribeProductsRequest) SetProductType(v string) *DescribeProductsRequest {
	s.ProductType = &v
	return s
}

func (s *DescribeProductsRequest) SetResourceCategoryId(v string) *DescribeProductsRequest {
	s.ResourceCategoryId = &v
	return s
}

func (s *DescribeProductsRequest) SetResourceOwnerIds(v []*int64) *DescribeProductsRequest {
	s.ResourceOwnerIds = v
	return s
}

func (s *DescribeProductsRequest) SetResourceRegionId(v string) *DescribeProductsRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *DescribeProductsRequest) Validate() error {
	return dara.Validate(s)
}
