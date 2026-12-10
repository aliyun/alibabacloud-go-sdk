// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionSummaryResponseBodyData) *GetStorageSuggestionSummaryResponseBody
	GetData() *GetStorageSuggestionSummaryResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionSummaryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionSummaryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionSummaryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionSummaryResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionSummaryResponseBody struct {
	// The tiered storage summary for the tenant in the requested region.
	Data *GetStorageSuggestionSummaryResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetStorageSuggestionSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryResponseBody) GetData() *GetStorageSuggestionSummaryResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionSummaryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionSummaryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionSummaryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionSummaryResponseBody) SetData(v *GetStorageSuggestionSummaryResponseBodyData) *GetStorageSuggestionSummaryResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBody) SetErrorCode(v string) *GetStorageSuggestionSummaryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBody) SetErrorMsg(v string) *GetStorageSuggestionSummaryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBody) SetHttpCode(v int32) *GetStorageSuggestionSummaryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBody) SetRequestId(v string) *GetStorageSuggestionSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionSummaryResponseBodyData struct {
	// The date of the statistics, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260101
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The storage volume and costs summarized by storage type and overall total.
	StorageCostInfoList []*GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList `json:"storageCostInfoList,omitempty" xml:"storageCostInfoList,omitempty" type:"Repeated"`
}

func (s GetStorageSuggestionSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionSummaryResponseBodyData) GetStorageCostInfoList() []*GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	return s.StorageCostInfoList
}

func (s *GetStorageSuggestionSummaryResponseBodyData) SetDate(v string) *GetStorageSuggestionSummaryResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyData) SetStorageCostInfoList(v []*GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) *GetStorageSuggestionSummaryResponseBodyData {
	s.StorageCostInfoList = v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyData) Validate() error {
	if s.StorageCostInfoList != nil {
		for _, item := range s.StorageCostInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList struct {
	// The current storage cost. The currency is specified by priceUnit.
	//
	// example:
	//
	// 100
	Price *float64 `json:"price,omitempty" xml:"price,omitempty"`
	// The currency of the cost. RMB indicates Chinese yuan, and DOLLAR indicates US dollars.
	//
	// example:
	//
	// RMB
	PriceUnit *string `json:"priceUnit,omitempty" xml:"priceUnit,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The estimated storage cost saved after the recommendation is applied. The currency is specified by priceUnit.
	//
	// example:
	//
	// 35
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// The current storage volume. The unit is specified by unit.
	//
	// example:
	//
	// 120
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The estimated storage cost after the recommended plan is applied. The currency is specified by priceUnit.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// The estimated storage volume of this storage type after the recommendation is implemented. The unit is specified by suggestedUnit.
	//
	// example:
	//
	// 75
	SuggestedSize *float64 `json:"suggestedSize,omitempty" xml:"suggestedSize,omitempty"`
	// The unit of the estimated storage volume after the plan is implemented.
	//
	// example:
	//
	// GB
	SuggestedUnit *string `json:"suggestedUnit,omitempty" xml:"suggestedUnit,omitempty"`
	// The summary dimension. standardStorage, lowFreqStorage, and longTermStorage indicate standard, low-frequency, and long-term storage, respectively. totalStorage indicates the total.
	//
	// example:
	//
	// standardStorage
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The unit of the current storage volume.
	//
	// example:
	//
	// GB
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetSuggestedSize() *float64 {
	return s.SuggestedSize
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetSuggestedUnit() *string {
	return s.SuggestedUnit
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetPrice(v float64) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetPriceUnit(v string) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetProject(v string) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetSavedPrice(v float64) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetSize(v float64) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetSuggestedSize(v float64) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedSize = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetSuggestedUnit(v string) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedUnit = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetType(v string) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) SetUnit(v string) *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionSummaryResponseBodyDataStorageCostInfoList) Validate() error {
	return dara.Validate(s)
}
