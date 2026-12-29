// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListIncidentsResponseBody
	GetCode() *int32
	SetData(v *ListIncidentsResponseBodyData) *ListIncidentsResponseBody
	GetData() *ListIncidentsResponseBodyData
	SetMessage(v string) *ListIncidentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIncidentsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIncidentsResponseBody
	GetSuccess() *bool
}

type ListIncidentsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 分页的服务事件列表
	Data      *ListIncidentsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                        `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                        `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                          `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIncidentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListIncidentsResponseBody) GetData() *ListIncidentsResponseBodyData {
	return s.Data
}

func (s *ListIncidentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIncidentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIncidentsResponseBody) SetCode(v int32) *ListIncidentsResponseBody {
	s.Code = &v
	return s
}

func (s *ListIncidentsResponseBody) SetData(v *ListIncidentsResponseBodyData) *ListIncidentsResponseBody {
	s.Data = v
	return s
}

func (s *ListIncidentsResponseBody) SetMessage(v string) *ListIncidentsResponseBody {
	s.Message = &v
	return s
}

func (s *ListIncidentsResponseBody) SetRequestId(v string) *ListIncidentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentsResponseBody) SetSuccess(v bool) *ListIncidentsResponseBody {
	s.Success = &v
	return s
}

func (s *ListIncidentsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentsResponseBodyData struct {
	ApiPagination *ListIncidentsResponseBodyDataApiPagination `json:"ApiPagination,omitempty" xml:"ApiPagination,omitempty" type:"Struct"`
	Data          []*ListIncidentsResponseBodyDataData        `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Total         *int64                                      `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListIncidentsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyData) GetApiPagination() *ListIncidentsResponseBodyDataApiPagination {
	return s.ApiPagination
}

func (s *ListIncidentsResponseBodyData) GetData() []*ListIncidentsResponseBodyDataData {
	return s.Data
}

func (s *ListIncidentsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListIncidentsResponseBodyData) SetApiPagination(v *ListIncidentsResponseBodyDataApiPagination) *ListIncidentsResponseBodyData {
	s.ApiPagination = v
	return s
}

func (s *ListIncidentsResponseBodyData) SetData(v []*ListIncidentsResponseBodyDataData) *ListIncidentsResponseBodyData {
	s.Data = v
	return s
}

func (s *ListIncidentsResponseBodyData) SetTotal(v int64) *ListIncidentsResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListIncidentsResponseBodyData) Validate() error {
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

type ListIncidentsResponseBodyDataApiPagination struct {
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	Page  *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
}

func (s ListIncidentsResponseBodyDataApiPagination) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataApiPagination) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataApiPagination) GetLimit() *int32 {
	return s.Limit
}

func (s *ListIncidentsResponseBodyDataApiPagination) GetPage() *int32 {
	return s.Page
}

func (s *ListIncidentsResponseBodyDataApiPagination) SetLimit(v int32) *ListIncidentsResponseBodyDataApiPagination {
	s.Limit = &v
	return s
}

func (s *ListIncidentsResponseBodyDataApiPagination) SetPage(v int32) *ListIncidentsResponseBodyDataApiPagination {
	s.Page = &v
	return s
}

func (s *ListIncidentsResponseBodyDataApiPagination) Validate() error {
	return dara.Validate(s)
}

type ListIncidentsResponseBodyDataData struct {
	GmtCreateTimeStamp  *int64                                             `json:"GmtCreateTimeStamp,omitempty" xml:"GmtCreateTimeStamp,omitempty"`
	ImpactProducts      []*ListIncidentsResponseBodyDataDataImpactProducts `json:"ImpactProducts,omitempty" xml:"ImpactProducts,omitempty" type:"Repeated"`
	ImpactRegions       []*ListIncidentsResponseBodyDataDataImpactRegions  `json:"ImpactRegions,omitempty" xml:"ImpactRegions,omitempty" type:"Repeated"`
	LastUpdateTimeStamp *int64                                             `json:"LastUpdateTimeStamp,omitempty" xml:"LastUpdateTimeStamp,omitempty"`
	// 事件类型，service_failure为服务异常
	PhdType        *string `json:"PhdType,omitempty" xml:"PhdType,omitempty"`
	StartTimeStamp *int64  `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
	// 状态，1处理中，2已完成
	Status *int32                                  `json:"Status,omitempty" xml:"Status,omitempty"`
	Title  *ListIncidentsResponseBodyDataDataTitle `json:"Title,omitempty" xml:"Title,omitempty" type:"Struct"`
	// 事件单号
	Vid *string `json:"Vid,omitempty" xml:"Vid,omitempty"`
}

func (s ListIncidentsResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataData) GetGmtCreateTimeStamp() *int64 {
	return s.GmtCreateTimeStamp
}

func (s *ListIncidentsResponseBodyDataData) GetImpactProducts() []*ListIncidentsResponseBodyDataDataImpactProducts {
	return s.ImpactProducts
}

func (s *ListIncidentsResponseBodyDataData) GetImpactRegions() []*ListIncidentsResponseBodyDataDataImpactRegions {
	return s.ImpactRegions
}

func (s *ListIncidentsResponseBodyDataData) GetLastUpdateTimeStamp() *int64 {
	return s.LastUpdateTimeStamp
}

func (s *ListIncidentsResponseBodyDataData) GetPhdType() *string {
	return s.PhdType
}

func (s *ListIncidentsResponseBodyDataData) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *ListIncidentsResponseBodyDataData) GetStatus() *int32 {
	return s.Status
}

func (s *ListIncidentsResponseBodyDataData) GetTitle() *ListIncidentsResponseBodyDataDataTitle {
	return s.Title
}

func (s *ListIncidentsResponseBodyDataData) GetVid() *string {
	return s.Vid
}

func (s *ListIncidentsResponseBodyDataData) SetGmtCreateTimeStamp(v int64) *ListIncidentsResponseBodyDataData {
	s.GmtCreateTimeStamp = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetImpactProducts(v []*ListIncidentsResponseBodyDataDataImpactProducts) *ListIncidentsResponseBodyDataData {
	s.ImpactProducts = v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetImpactRegions(v []*ListIncidentsResponseBodyDataDataImpactRegions) *ListIncidentsResponseBodyDataData {
	s.ImpactRegions = v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetLastUpdateTimeStamp(v int64) *ListIncidentsResponseBodyDataData {
	s.LastUpdateTimeStamp = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetPhdType(v string) *ListIncidentsResponseBodyDataData {
	s.PhdType = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetStartTimeStamp(v int64) *ListIncidentsResponseBodyDataData {
	s.StartTimeStamp = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetStatus(v int32) *ListIncidentsResponseBodyDataData {
	s.Status = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetTitle(v *ListIncidentsResponseBodyDataDataTitle) *ListIncidentsResponseBodyDataData {
	s.Title = v
	return s
}

func (s *ListIncidentsResponseBodyDataData) SetVid(v string) *ListIncidentsResponseBodyDataData {
	s.Vid = &v
	return s
}

func (s *ListIncidentsResponseBodyDataData) Validate() error {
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

type ListIncidentsResponseBodyDataDataImpactProducts struct {
	ProductCode *string                                                     `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	ProductName *ListIncidentsResponseBodyDataDataImpactProductsProductName `json:"ProductName,omitempty" xml:"ProductName,omitempty" type:"Struct"`
}

func (s ListIncidentsResponseBodyDataDataImpactProducts) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataDataImpactProducts) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataDataImpactProducts) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListIncidentsResponseBodyDataDataImpactProducts) GetProductName() *ListIncidentsResponseBodyDataDataImpactProductsProductName {
	return s.ProductName
}

func (s *ListIncidentsResponseBodyDataDataImpactProducts) SetProductCode(v string) *ListIncidentsResponseBodyDataDataImpactProducts {
	s.ProductCode = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactProducts) SetProductName(v *ListIncidentsResponseBodyDataDataImpactProductsProductName) *ListIncidentsResponseBodyDataDataImpactProducts {
	s.ProductName = v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactProducts) Validate() error {
	if s.ProductName != nil {
		if err := s.ProductName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentsResponseBodyDataDataImpactProductsProductName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentsResponseBodyDataDataImpactProductsProductName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataDataImpactProductsProductName) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataDataImpactProductsProductName) GetEn() *string {
	return s.En
}

func (s *ListIncidentsResponseBodyDataDataImpactProductsProductName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentsResponseBodyDataDataImpactProductsProductName) SetEn(v string) *ListIncidentsResponseBodyDataDataImpactProductsProductName {
	s.En = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactProductsProductName) SetZh(v string) *ListIncidentsResponseBodyDataDataImpactProductsProductName {
	s.Zh = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactProductsProductName) Validate() error {
	return dara.Validate(s)
}

type ListIncidentsResponseBodyDataDataImpactRegions struct {
	RegionCode *string                                                   `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	RegionName *ListIncidentsResponseBodyDataDataImpactRegionsRegionName `json:"RegionName,omitempty" xml:"RegionName,omitempty" type:"Struct"`
}

func (s ListIncidentsResponseBodyDataDataImpactRegions) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataDataImpactRegions) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataDataImpactRegions) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListIncidentsResponseBodyDataDataImpactRegions) GetRegionName() *ListIncidentsResponseBodyDataDataImpactRegionsRegionName {
	return s.RegionName
}

func (s *ListIncidentsResponseBodyDataDataImpactRegions) SetRegionCode(v string) *ListIncidentsResponseBodyDataDataImpactRegions {
	s.RegionCode = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactRegions) SetRegionName(v *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) *ListIncidentsResponseBodyDataDataImpactRegions {
	s.RegionName = v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactRegions) Validate() error {
	if s.RegionName != nil {
		if err := s.RegionName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentsResponseBodyDataDataImpactRegionsRegionName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentsResponseBodyDataDataImpactRegionsRegionName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataDataImpactRegionsRegionName) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) GetEn() *string {
	return s.En
}

func (s *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) SetEn(v string) *ListIncidentsResponseBodyDataDataImpactRegionsRegionName {
	s.En = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) SetZh(v string) *ListIncidentsResponseBodyDataDataImpactRegionsRegionName {
	s.Zh = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataImpactRegionsRegionName) Validate() error {
	return dara.Validate(s)
}

type ListIncidentsResponseBodyDataDataTitle struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentsResponseBodyDataDataTitle) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBodyDataDataTitle) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBodyDataDataTitle) GetEn() *string {
	return s.En
}

func (s *ListIncidentsResponseBodyDataDataTitle) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentsResponseBodyDataDataTitle) SetEn(v string) *ListIncidentsResponseBodyDataDataTitle {
	s.En = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataTitle) SetZh(v string) *ListIncidentsResponseBodyDataDataTitle {
	s.Zh = &v
	return s
}

func (s *ListIncidentsResponseBodyDataDataTitle) Validate() error {
	return dara.Validate(s)
}
