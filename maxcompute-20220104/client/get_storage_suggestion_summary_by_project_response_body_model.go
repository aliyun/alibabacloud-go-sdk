// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionSummaryByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionSummaryByProjectResponseBodyData) *GetStorageSuggestionSummaryByProjectResponseBody
	GetData() *GetStorageSuggestionSummaryByProjectResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionSummaryByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionSummaryByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionSummaryByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionSummaryByProjectResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionSummaryByProjectResponseBody struct {
	// The tiered storage summary for the specified project.
	Data *GetStorageSuggestionSummaryByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetStorageSuggestionSummaryByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) GetData() *GetStorageSuggestionSummaryByProjectResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) SetData(v *GetStorageSuggestionSummaryByProjectResponseBodyData) *GetStorageSuggestionSummaryByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) SetErrorCode(v string) *GetStorageSuggestionSummaryByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) SetErrorMsg(v string) *GetStorageSuggestionSummaryByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) SetHttpCode(v int32) *GetStorageSuggestionSummaryByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) SetRequestId(v string) *GetStorageSuggestionSummaryByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionSummaryByProjectResponseBodyData struct {
	// The date corresponding to the statistics, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260101
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The storage volume and costs aggregated by storage type and overall total.
	StorageCostInfoList []*GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList `json:"storageCostInfoList,omitempty" xml:"storageCostInfoList,omitempty" type:"Repeated"`
}

func (s GetStorageSuggestionSummaryByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyData) GetStorageCostInfoList() []*GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	return s.StorageCostInfoList
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyData) SetDate(v string) *GetStorageSuggestionSummaryByProjectResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyData) SetStorageCostInfoList(v []*GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) *GetStorageSuggestionSummaryByProjectResponseBodyData {
	s.StorageCostInfoList = v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyData) Validate() error {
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

type GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList struct {
	// The current storage cost. The currency is indicated by priceUnit.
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
	// The name of the MaxCompute project to which this summary belongs.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The estimated storage cost saved after applying the suggestion. The currency is indicated by priceUnit.
	//
	// example:
	//
	// 35
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// The current storage volume. The unit is indicated by unit.
	//
	// example:
	//
	// 120
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The estimated storage cost after applying the suggested plan. The currency is indicated by priceUnit.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// The estimated storage volume of this storage type after implementing the suggestion. The unit is indicated by suggestedUnit.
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
	// The aggregation dimension. standardStorage, lowFreqStorage, and longTermStorage indicate standard, low-frequency, and long-term storage respectively, and totalStorage indicates the total.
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

func (s GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetSuggestedSize() *float64 {
	return s.SuggestedSize
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetSuggestedUnit() *string {
	return s.SuggestedUnit
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetPrice(v float64) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetPriceUnit(v string) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetProject(v string) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetSavedPrice(v float64) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetSize(v float64) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetSuggestedSize(v float64) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.SuggestedSize = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetSuggestedUnit(v string) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.SuggestedUnit = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetType(v string) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) SetUnit(v string) *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionSummaryByProjectResponseBodyDataStorageCostInfoList) Validate() error {
	return dara.Validate(s)
}
