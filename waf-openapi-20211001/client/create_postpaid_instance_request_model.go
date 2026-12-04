// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePostpaidInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreatePostpaidInstanceRequest
	GetRegionId() *string
	SetResourceManagerResourceGroupId(v string) *CreatePostpaidInstanceRequest
	GetResourceManagerResourceGroupId() *string
	SetSaleSpec(v *CreatePostpaidInstanceRequestSaleSpec) *CreatePostpaidInstanceRequest
	GetSaleSpec() *CreatePostpaidInstanceRequestSaleSpec
}

type CreatePostpaidInstanceRequest struct {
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
	SaleSpec *CreatePostpaidInstanceRequestSaleSpec `json:"SaleSpec,omitempty" xml:"SaleSpec,omitempty" type:"Struct"`
}

func (s CreatePostpaidInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePostpaidInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreatePostpaidInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreatePostpaidInstanceRequest) GetResourceManagerResourceGroupId() *string {
	return s.ResourceManagerResourceGroupId
}

func (s *CreatePostpaidInstanceRequest) GetSaleSpec() *CreatePostpaidInstanceRequestSaleSpec {
	return s.SaleSpec
}

func (s *CreatePostpaidInstanceRequest) SetRegionId(v string) *CreatePostpaidInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *CreatePostpaidInstanceRequest) SetResourceManagerResourceGroupId(v string) *CreatePostpaidInstanceRequest {
	s.ResourceManagerResourceGroupId = &v
	return s
}

func (s *CreatePostpaidInstanceRequest) SetSaleSpec(v *CreatePostpaidInstanceRequestSaleSpec) *CreatePostpaidInstanceRequest {
	s.SaleSpec = v
	return s
}

func (s *CreatePostpaidInstanceRequest) Validate() error {
	if s.SaleSpec != nil {
		if err := s.SaleSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreatePostpaidInstanceRequestSaleSpec struct {
	// Specifies whether to enable Log Service.
	//
	// example:
	//
	// true
	LogService *bool `json:"LogService,omitempty" xml:"LogService,omitempty"`
	// The storage capacity of Log Service.
	//
	// example:
	//
	// 0.5
	LogStorage *float64 `json:"LogStorage,omitempty" xml:"LogStorage,omitempty"`
}

func (s CreatePostpaidInstanceRequestSaleSpec) String() string {
	return dara.Prettify(s)
}

func (s CreatePostpaidInstanceRequestSaleSpec) GoString() string {
	return s.String()
}

func (s *CreatePostpaidInstanceRequestSaleSpec) GetLogService() *bool {
	return s.LogService
}

func (s *CreatePostpaidInstanceRequestSaleSpec) GetLogStorage() *float64 {
	return s.LogStorage
}

func (s *CreatePostpaidInstanceRequestSaleSpec) SetLogService(v bool) *CreatePostpaidInstanceRequestSaleSpec {
	s.LogService = &v
	return s
}

func (s *CreatePostpaidInstanceRequestSaleSpec) SetLogStorage(v float64) *CreatePostpaidInstanceRequestSaleSpec {
	s.LogStorage = &v
	return s
}

func (s *CreatePostpaidInstanceRequestSaleSpec) Validate() error {
	return dara.Validate(s)
}
