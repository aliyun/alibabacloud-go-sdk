// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListServiceIncidentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListServiceIncidentsResponseBody
	GetCode() *int32
	SetData(v *ListServiceIncidentsResponseBodyData) *ListServiceIncidentsResponseBody
	GetData() *ListServiceIncidentsResponseBodyData
	SetMessage(v string) *ListServiceIncidentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListServiceIncidentsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListServiceIncidentsResponseBody
	GetSuccess() *bool
}

type ListServiceIncidentsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 分页的服务异常事件列表
	Data      *ListServiceIncidentsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                               `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                               `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                 `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListServiceIncidentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListServiceIncidentsResponseBody) GetData() *ListServiceIncidentsResponseBodyData {
	return s.Data
}

func (s *ListServiceIncidentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListServiceIncidentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListServiceIncidentsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListServiceIncidentsResponseBody) SetCode(v int32) *ListServiceIncidentsResponseBody {
	s.Code = &v
	return s
}

func (s *ListServiceIncidentsResponseBody) SetData(v *ListServiceIncidentsResponseBodyData) *ListServiceIncidentsResponseBody {
	s.Data = v
	return s
}

func (s *ListServiceIncidentsResponseBody) SetMessage(v string) *ListServiceIncidentsResponseBody {
	s.Message = &v
	return s
}

func (s *ListServiceIncidentsResponseBody) SetRequestId(v string) *ListServiceIncidentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListServiceIncidentsResponseBody) SetSuccess(v bool) *ListServiceIncidentsResponseBody {
	s.Success = &v
	return s
}

func (s *ListServiceIncidentsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListServiceIncidentsResponseBodyData struct {
	ApiPagination *ListServiceIncidentsResponseBodyDataApiPagination `json:"ApiPagination,omitempty" xml:"ApiPagination,omitempty" type:"Struct"`
	Data          []*ListServiceIncidentsResponseBodyDataData        `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Total         *int64                                             `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListServiceIncidentsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyData) GetApiPagination() *ListServiceIncidentsResponseBodyDataApiPagination {
	return s.ApiPagination
}

func (s *ListServiceIncidentsResponseBodyData) GetData() []*ListServiceIncidentsResponseBodyDataData {
	return s.Data
}

func (s *ListServiceIncidentsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListServiceIncidentsResponseBodyData) SetApiPagination(v *ListServiceIncidentsResponseBodyDataApiPagination) *ListServiceIncidentsResponseBodyData {
	s.ApiPagination = v
	return s
}

func (s *ListServiceIncidentsResponseBodyData) SetData(v []*ListServiceIncidentsResponseBodyDataData) *ListServiceIncidentsResponseBodyData {
	s.Data = v
	return s
}

func (s *ListServiceIncidentsResponseBodyData) SetTotal(v int64) *ListServiceIncidentsResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyData) Validate() error {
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

type ListServiceIncidentsResponseBodyDataApiPagination struct {
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	Page  *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
}

func (s ListServiceIncidentsResponseBodyDataApiPagination) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataApiPagination) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataApiPagination) GetLimit() *int32 {
	return s.Limit
}

func (s *ListServiceIncidentsResponseBodyDataApiPagination) GetPage() *int32 {
	return s.Page
}

func (s *ListServiceIncidentsResponseBodyDataApiPagination) SetLimit(v int32) *ListServiceIncidentsResponseBodyDataApiPagination {
	s.Limit = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataApiPagination) SetPage(v int32) *ListServiceIncidentsResponseBodyDataApiPagination {
	s.Page = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataApiPagination) Validate() error {
	return dara.Validate(s)
}

type ListServiceIncidentsResponseBodyDataData struct {
	GmtCreateTimeStamp  *int64                                                    `json:"GmtCreateTimeStamp,omitempty" xml:"GmtCreateTimeStamp,omitempty"`
	ImpactProducts      []*ListServiceIncidentsResponseBodyDataDataImpactProducts `json:"ImpactProducts,omitempty" xml:"ImpactProducts,omitempty" type:"Repeated"`
	ImpactRegions       []*ListServiceIncidentsResponseBodyDataDataImpactRegions  `json:"ImpactRegions,omitempty" xml:"ImpactRegions,omitempty" type:"Repeated"`
	LastUpdateTimeStamp *int64                                                    `json:"LastUpdateTimeStamp,omitempty" xml:"LastUpdateTimeStamp,omitempty"`
	// 事件类型，service_failure为服务异常
	PhdType        *string `json:"PhdType,omitempty" xml:"PhdType,omitempty"`
	StartTimeStamp *int64  `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
	// 状态，1处理中，2已完成
	Status *int32                                         `json:"Status,omitempty" xml:"Status,omitempty"`
	Title  *ListServiceIncidentsResponseBodyDataDataTitle `json:"Title,omitempty" xml:"Title,omitempty" type:"Struct"`
	// 事件单号
	Vid *string `json:"Vid,omitempty" xml:"Vid,omitempty"`
}

func (s ListServiceIncidentsResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataData) GetGmtCreateTimeStamp() *int64 {
	return s.GmtCreateTimeStamp
}

func (s *ListServiceIncidentsResponseBodyDataData) GetImpactProducts() []*ListServiceIncidentsResponseBodyDataDataImpactProducts {
	return s.ImpactProducts
}

func (s *ListServiceIncidentsResponseBodyDataData) GetImpactRegions() []*ListServiceIncidentsResponseBodyDataDataImpactRegions {
	return s.ImpactRegions
}

func (s *ListServiceIncidentsResponseBodyDataData) GetLastUpdateTimeStamp() *int64 {
	return s.LastUpdateTimeStamp
}

func (s *ListServiceIncidentsResponseBodyDataData) GetPhdType() *string {
	return s.PhdType
}

func (s *ListServiceIncidentsResponseBodyDataData) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *ListServiceIncidentsResponseBodyDataData) GetStatus() *int32 {
	return s.Status
}

func (s *ListServiceIncidentsResponseBodyDataData) GetTitle() *ListServiceIncidentsResponseBodyDataDataTitle {
	return s.Title
}

func (s *ListServiceIncidentsResponseBodyDataData) GetVid() *string {
	return s.Vid
}

func (s *ListServiceIncidentsResponseBodyDataData) SetGmtCreateTimeStamp(v int64) *ListServiceIncidentsResponseBodyDataData {
	s.GmtCreateTimeStamp = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetImpactProducts(v []*ListServiceIncidentsResponseBodyDataDataImpactProducts) *ListServiceIncidentsResponseBodyDataData {
	s.ImpactProducts = v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetImpactRegions(v []*ListServiceIncidentsResponseBodyDataDataImpactRegions) *ListServiceIncidentsResponseBodyDataData {
	s.ImpactRegions = v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetLastUpdateTimeStamp(v int64) *ListServiceIncidentsResponseBodyDataData {
	s.LastUpdateTimeStamp = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetPhdType(v string) *ListServiceIncidentsResponseBodyDataData {
	s.PhdType = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetStartTimeStamp(v int64) *ListServiceIncidentsResponseBodyDataData {
	s.StartTimeStamp = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetStatus(v int32) *ListServiceIncidentsResponseBodyDataData {
	s.Status = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetTitle(v *ListServiceIncidentsResponseBodyDataDataTitle) *ListServiceIncidentsResponseBodyDataData {
	s.Title = v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) SetVid(v string) *ListServiceIncidentsResponseBodyDataData {
	s.Vid = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataData) Validate() error {
	if s.ImpactProducts != nil {
		for _, item := range s.ImpactProducts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ImpactRegions != nil {
		for _, item := range s.ImpactRegions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Title != nil {
		if err := s.Title.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListServiceIncidentsResponseBodyDataDataImpactProducts struct {
	ProductCode *string                                                            `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	ProductName *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName `json:"ProductName,omitempty" xml:"ProductName,omitempty" type:"Struct"`
}

func (s ListServiceIncidentsResponseBodyDataDataImpactProducts) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataDataImpactProducts) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProducts) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProducts) GetProductName() *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName {
	return s.ProductName
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProducts) SetProductCode(v string) *ListServiceIncidentsResponseBodyDataDataImpactProducts {
	s.ProductCode = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProducts) SetProductName(v *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) *ListServiceIncidentsResponseBodyDataDataImpactProducts {
	s.ProductName = v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProducts) Validate() error {
	if s.ProductName != nil {
		if err := s.ProductName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListServiceIncidentsResponseBodyDataDataImpactProductsProductName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) GetEn() *string {
	return s.En
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) GetZh() *string {
	return s.Zh
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) SetEn(v string) *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName {
	s.En = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) SetZh(v string) *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName {
	s.Zh = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactProductsProductName) Validate() error {
	return dara.Validate(s)
}

type ListServiceIncidentsResponseBodyDataDataImpactRegions struct {
	RegionCode *string                                                          `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	RegionName *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName `json:"RegionName,omitempty" xml:"RegionName,omitempty" type:"Struct"`
}

func (s ListServiceIncidentsResponseBodyDataDataImpactRegions) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataDataImpactRegions) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegions) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegions) GetRegionName() *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName {
	return s.RegionName
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegions) SetRegionCode(v string) *ListServiceIncidentsResponseBodyDataDataImpactRegions {
	s.RegionCode = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegions) SetRegionName(v *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) *ListServiceIncidentsResponseBodyDataDataImpactRegions {
	s.RegionName = v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegions) Validate() error {
	if s.RegionName != nil {
		if err := s.RegionName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) GetEn() *string {
	return s.En
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) GetZh() *string {
	return s.Zh
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) SetEn(v string) *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName {
	s.En = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) SetZh(v string) *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName {
	s.Zh = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataImpactRegionsRegionName) Validate() error {
	return dara.Validate(s)
}

type ListServiceIncidentsResponseBodyDataDataTitle struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListServiceIncidentsResponseBodyDataDataTitle) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsResponseBodyDataDataTitle) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsResponseBodyDataDataTitle) GetEn() *string {
	return s.En
}

func (s *ListServiceIncidentsResponseBodyDataDataTitle) GetZh() *string {
	return s.Zh
}

func (s *ListServiceIncidentsResponseBodyDataDataTitle) SetEn(v string) *ListServiceIncidentsResponseBodyDataDataTitle {
	s.En = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataTitle) SetZh(v string) *ListServiceIncidentsResponseBodyDataDataTitle {
	s.Zh = &v
	return s
}

func (s *ListServiceIncidentsResponseBodyDataDataTitle) Validate() error {
	return dara.Validate(s)
}
