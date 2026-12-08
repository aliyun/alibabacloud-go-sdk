// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProductsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProductType(v string) *DescribeProductsShrinkRequest
	GetProductType() *string
	SetResourceCategoryId(v string) *DescribeProductsShrinkRequest
	GetResourceCategoryId() *string
	SetResourceOwnerIdsShrink(v string) *DescribeProductsShrinkRequest
	GetResourceOwnerIdsShrink() *string
	SetResourceRegionId(v string) *DescribeProductsShrinkRequest
	GetResourceRegionId() *string
}

type DescribeProductsShrinkRequest struct {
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
	ResourceOwnerIdsShrink *string `json:"ResourceOwnerIds,omitempty" xml:"ResourceOwnerIds,omitempty"`
	// The region ID where the resource resides. Filters the resource calculation results by the specified region. If this parameter is not specified, no filtering is applied. Separate multiple region IDs with commas (,).
	//
	// example:
	//
	// cn-shanghai
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
}

func (s DescribeProductsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProductsShrinkRequest) GoString() string {
	return s.String()
}

func (s *DescribeProductsShrinkRequest) GetProductType() *string {
	return s.ProductType
}

func (s *DescribeProductsShrinkRequest) GetResourceCategoryId() *string {
	return s.ResourceCategoryId
}

func (s *DescribeProductsShrinkRequest) GetResourceOwnerIdsShrink() *string {
	return s.ResourceOwnerIdsShrink
}

func (s *DescribeProductsShrinkRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *DescribeProductsShrinkRequest) SetProductType(v string) *DescribeProductsShrinkRequest {
	s.ProductType = &v
	return s
}

func (s *DescribeProductsShrinkRequest) SetResourceCategoryId(v string) *DescribeProductsShrinkRequest {
	s.ResourceCategoryId = &v
	return s
}

func (s *DescribeProductsShrinkRequest) SetResourceOwnerIdsShrink(v string) *DescribeProductsShrinkRequest {
	s.ResourceOwnerIdsShrink = &v
	return s
}

func (s *DescribeProductsShrinkRequest) SetResourceRegionId(v string) *DescribeProductsShrinkRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *DescribeProductsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
