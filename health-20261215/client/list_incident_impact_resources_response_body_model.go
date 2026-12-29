// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListIncidentImpactResourcesResponseBody
	GetCode() *int32
	SetData(v *ListIncidentImpactResourcesResponseBodyData) *ListIncidentImpactResourcesResponseBody
	GetData() *ListIncidentImpactResourcesResponseBodyData
	SetMessage(v string) *ListIncidentImpactResourcesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIncidentImpactResourcesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIncidentImpactResourcesResponseBody
	GetSuccess() *bool
}

type ListIncidentImpactResourcesResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 分页的影响资源列表
	Data      *ListIncidentImpactResourcesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                                      `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                        `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListIncidentImpactResourcesResponseBody) GetData() *ListIncidentImpactResourcesResponseBodyData {
	return s.Data
}

func (s *ListIncidentImpactResourcesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIncidentImpactResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentImpactResourcesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIncidentImpactResourcesResponseBody) SetCode(v int32) *ListIncidentImpactResourcesResponseBody {
	s.Code = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBody) SetData(v *ListIncidentImpactResourcesResponseBodyData) *ListIncidentImpactResourcesResponseBody {
	s.Data = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBody) SetMessage(v string) *ListIncidentImpactResourcesResponseBody {
	s.Message = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBody) SetRequestId(v string) *ListIncidentImpactResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBody) SetSuccess(v bool) *ListIncidentImpactResourcesResponseBody {
	s.Success = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactResourcesResponseBodyData struct {
	ApiPagination *ListIncidentImpactResourcesResponseBodyDataApiPagination `json:"ApiPagination,omitempty" xml:"ApiPagination,omitempty" type:"Struct"`
	Data          []*ListIncidentImpactResourcesResponseBodyDataData        `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Total         *int64                                                    `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyData) GetApiPagination() *ListIncidentImpactResourcesResponseBodyDataApiPagination {
	return s.ApiPagination
}

func (s *ListIncidentImpactResourcesResponseBodyData) GetData() []*ListIncidentImpactResourcesResponseBodyDataData {
	return s.Data
}

func (s *ListIncidentImpactResourcesResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListIncidentImpactResourcesResponseBodyData) SetApiPagination(v *ListIncidentImpactResourcesResponseBodyDataApiPagination) *ListIncidentImpactResourcesResponseBodyData {
	s.ApiPagination = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyData) SetData(v []*ListIncidentImpactResourcesResponseBodyDataData) *ListIncidentImpactResourcesResponseBodyData {
	s.Data = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyData) SetTotal(v int64) *ListIncidentImpactResourcesResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyData) Validate() error {
	if s.ApiPagination != nil {
		if err := s.ApiPagination.Validate(); err != nil {
			return err
		}
	}
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIncidentImpactResourcesResponseBodyDataApiPagination struct {
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	Page  *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBodyDataApiPagination) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataApiPagination) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataApiPagination) GetLimit() *int32 {
	return s.Limit
}

func (s *ListIncidentImpactResourcesResponseBodyDataApiPagination) GetPage() *int32 {
	return s.Page
}

func (s *ListIncidentImpactResourcesResponseBodyDataApiPagination) SetLimit(v int32) *ListIncidentImpactResourcesResponseBodyDataApiPagination {
	s.Limit = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataApiPagination) SetPage(v int32) *ListIncidentImpactResourcesResponseBodyDataApiPagination {
	s.Page = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataApiPagination) Validate() error {
	return dara.Validate(s)
}

type ListIncidentImpactResourcesResponseBodyDataData struct {
	Product    *ListIncidentImpactResourcesResponseBodyDataDataProduct `json:"Product,omitempty" xml:"Product,omitempty" type:"Struct"`
	Region     *ListIncidentImpactResourcesResponseBodyDataDataRegion  `json:"Region,omitempty" xml:"Region,omitempty" type:"Struct"`
	ResourceId *string                                                 `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) GetProduct() *ListIncidentImpactResourcesResponseBodyDataDataProduct {
	return s.Product
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) GetRegion() *ListIncidentImpactResourcesResponseBodyDataDataRegion {
	return s.Region
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) SetProduct(v *ListIncidentImpactResourcesResponseBodyDataDataProduct) *ListIncidentImpactResourcesResponseBodyDataData {
	s.Product = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) SetRegion(v *ListIncidentImpactResourcesResponseBodyDataDataRegion) *ListIncidentImpactResourcesResponseBodyDataData {
	s.Region = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) SetResourceId(v string) *ListIncidentImpactResourcesResponseBodyDataData {
	s.ResourceId = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataData) Validate() error {
	if s.Product != nil {
		if err := s.Product.Validate(); err != nil {
			return err
		}
	}
	if s.Region != nil {
		if err := s.Region.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactResourcesResponseBodyDataDataProduct struct {
	ProductCode *string                                                            `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	ProductName *ListIncidentImpactResourcesResponseBodyDataDataProductProductName `json:"ProductName,omitempty" xml:"ProductName,omitempty" type:"Struct"`
}

func (s ListIncidentImpactResourcesResponseBodyDataDataProduct) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataDataProduct) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProduct) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProduct) GetProductName() *ListIncidentImpactResourcesResponseBodyDataDataProductProductName {
	return s.ProductName
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProduct) SetProductCode(v string) *ListIncidentImpactResourcesResponseBodyDataDataProduct {
	s.ProductCode = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProduct) SetProductName(v *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) *ListIncidentImpactResourcesResponseBodyDataDataProduct {
	s.ProductName = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProduct) Validate() error {
	if s.ProductName != nil {
		if err := s.ProductName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactResourcesResponseBodyDataDataProductProductName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBodyDataDataProductProductName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataDataProductProductName) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) GetEn() *string {
	return s.En
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) SetEn(v string) *ListIncidentImpactResourcesResponseBodyDataDataProductProductName {
	s.En = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) SetZh(v string) *ListIncidentImpactResourcesResponseBodyDataDataProductProductName {
	s.Zh = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataProductProductName) Validate() error {
	return dara.Validate(s)
}

type ListIncidentImpactResourcesResponseBodyDataDataRegion struct {
	RegionCode *string                                                          `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	RegionName *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName `json:"RegionName,omitempty" xml:"RegionName,omitempty" type:"Struct"`
}

func (s ListIncidentImpactResourcesResponseBodyDataDataRegion) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataDataRegion) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegion) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegion) GetRegionName() *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName {
	return s.RegionName
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegion) SetRegionCode(v string) *ListIncidentImpactResourcesResponseBodyDataDataRegion {
	s.RegionCode = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegion) SetRegionName(v *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) *ListIncidentImpactResourcesResponseBodyDataDataRegion {
	s.RegionName = v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegion) Validate() error {
	if s.RegionName != nil {
		if err := s.RegionName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) GetEn() *string {
	return s.En
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) SetEn(v string) *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName {
	s.En = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) SetZh(v string) *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName {
	s.Zh = &v
	return s
}

func (s *ListIncidentImpactResourcesResponseBodyDataDataRegionRegionName) Validate() error {
	return dara.Validate(s)
}
