// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProductRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *CreateProductRequest
	GetLang() *string
	SetProductName(v string) *CreateProductRequest
	GetProductName() *string
	SetRegionId(v string) *CreateProductRequest
	GetRegionId() *string
	SetRoleFor(v int64) *CreateProductRequest
	GetRoleFor() *int64
	SetVendorName(v string) *CreateProductRequest
	GetVendorName() *string
}

type CreateProductRequest struct {
	// The language of the response message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// Note: This parameter is required. If you do not specify this parameter, the service returns a 400 error with the message "The specified Lang can not be empty."
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the product.
	//
	// example:
	//
	// alibaba_cloud_sas
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response (CTDR) is located. Select the region of the management center based on the region where your assets are deployed. Valid values:
	//
	// - cn-hangzhou: Assets are located in the Chinese mainland.
	//
	// - ap-southeast-1: Assets are located outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator switches to.
	//
	// example:
	//
	// 173326*******
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The name of the vendor.
	//
	// example:
	//
	// 111
	VendorName *string `json:"VendorName,omitempty" xml:"VendorName,omitempty"`
}

func (s CreateProductRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProductRequest) GoString() string {
	return s.String()
}

func (s *CreateProductRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateProductRequest) GetProductName() *string {
	return s.ProductName
}

func (s *CreateProductRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateProductRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *CreateProductRequest) GetVendorName() *string {
	return s.VendorName
}

func (s *CreateProductRequest) SetLang(v string) *CreateProductRequest {
	s.Lang = &v
	return s
}

func (s *CreateProductRequest) SetProductName(v string) *CreateProductRequest {
	s.ProductName = &v
	return s
}

func (s *CreateProductRequest) SetRegionId(v string) *CreateProductRequest {
	s.RegionId = &v
	return s
}

func (s *CreateProductRequest) SetRoleFor(v int64) *CreateProductRequest {
	s.RoleFor = &v
	return s
}

func (s *CreateProductRequest) SetVendorName(v string) *CreateProductRequest {
	s.VendorName = &v
	return s
}

func (s *CreateProductRequest) Validate() error {
	return dara.Validate(s)
}
