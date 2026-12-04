// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePostpaidInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreatePostpaidInstanceShrinkRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreatePostpaidInstanceShrinkRequest
	GetResourceManagerResourceGroupId() *string
	SetSaleSpecShrink(v string) *CreatePostpaidInstanceShrinkRequest
	GetSaleSpecShrink() *string
}

type CreatePostpaidInstanceShrinkRequest struct {
	// The region where the WAF instance resides. Valid values:
	//
	// - **cn-hangzhou**: the Chinese mainland.
	//
	// - **ap-southeast-1**: outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the Alibaba Cloud resource group.
	//
	// example:
	//
	// rg-acfm4gh****wela
	ResourceManagerResourceGroupId *string `json:"ResourceManagerResourceGroupId,omitempty" xml:"ResourceManagerResourceGroupId,omitempty"`
	// The sale features of the instance.
	SaleSpecShrink *string `json:"SaleSpec,omitempty" xml:"SaleSpec,omitempty"`
}

func (s CreatePostpaidInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePostpaidInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreatePostpaidInstanceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreatePostpaidInstanceShrinkRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreatePostpaidInstanceShrinkRequest) GetSaleSpecShrink() *string {
	return s.SaleSpecShrink
}

func (s *CreatePostpaidInstanceShrinkRequest) SetRegionId(v string) *CreatePostpaidInstanceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreatePostpaidInstanceShrinkRequest) SetResourceManagerResourceGroupId(v string) *CreatePostpaidInstanceShrinkRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreatePostpaidInstanceShrinkRequest) SetSaleSpecShrink(v string) *CreatePostpaidInstanceShrinkRequest {
	s.SaleSpecShrink = &v
	return s
}

func (s *CreatePostpaidInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}
