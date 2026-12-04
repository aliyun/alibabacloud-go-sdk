// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionEstimateSummaryResponseBodyData) *GetStorageSuggestionEstimateSummaryResponseBody
	GetData() *GetStorageSuggestionEstimateSummaryResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionEstimateSummaryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionEstimateSummaryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionEstimateSummaryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionEstimateSummaryResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionEstimateSummaryResponseBody struct {
	// The estimation summary for the specified project. If computation is in progress, a comment is returned.
	Data *GetStorageSuggestionEstimateSummaryResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting API calls.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetStorageSuggestionEstimateSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) GetData() *GetStorageSuggestionEstimateSummaryResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) SetData(v *GetStorageSuggestionEstimateSummaryResponseBodyData) *GetStorageSuggestionEstimateSummaryResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) SetErrorCode(v string) *GetStorageSuggestionEstimateSummaryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) SetErrorMsg(v string) *GetStorageSuggestionEstimateSummaryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) SetHttpCode(v int32) *GetStorageSuggestionEstimateSummaryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) SetRequestId(v string) *GetStorageSuggestionEstimateSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionEstimateSummaryResponseBodyData struct {
	// The prompt returned when the estimation is incomplete. You can perform a parameter query later with the original parameters after receiving this prompt.
	//
	// example:
	//
	// Storage cost estimation in progress
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The date to which the estimation result belongs, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260102
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The estimation results summarized by storage type and overall total.
	StorageCostInfoList []*GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList `json:"storageCostInfoList,omitempty" xml:"storageCostInfoList,omitempty" type:"Repeated"`
}

func (s GetStorageSuggestionEstimateSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) GetStorageCostInfoList() []*GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	return s.StorageCostInfoList
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) SetComment(v string) *GetStorageSuggestionEstimateSummaryResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) SetDate(v string) *GetStorageSuggestionEstimateSummaryResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) SetStorageCostInfoList(v []*GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) *GetStorageSuggestionEstimateSummaryResponseBodyData {
	s.StorageCostInfoList = v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyData) Validate() error {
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

type GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList struct {
	// The difference in access cost caused by the plan change. The currency is specified by priceUnit.
	//
	// example:
	//
	// 4
	CostInputAmountPrice *float64 `json:"costInputAmountPrice,omitempty" xml:"costInputAmountPrice,omitempty"`
	// The amount of accessed data in the current plan. The unit is specified by inputAmountUnit.
	//
	// example:
	//
	// 24
	InputAmount *float64 `json:"inputAmount,omitempty" xml:"inputAmount,omitempty"`
	// The current access cost. The currency is specified by priceUnit.
	//
	// example:
	//
	// 8
	InputAmountPrice *float64 `json:"inputAmountPrice,omitempty" xml:"inputAmountPrice,omitempty"`
	// The unit of the current accessed data amount.
	//
	// example:
	//
	// GB
	InputAmountUnit *string `json:"inputAmountUnit,omitempty" xml:"inputAmountUnit,omitempty"`
	// The current storage cost. The currency is specified by priceUnit.
	//
	// example:
	//
	// 100
	Price *float64 `json:"price,omitempty" xml:"price,omitempty"`
	// The currency of the cost. RMB indicates RMB. DOLLAR indicates USD.
	//
	// example:
	//
	// RMB
	PriceUnit *string `json:"priceUnit,omitempty" xml:"priceUnit,omitempty"`
	// The name of the MaxCompute project to which the summary belongs.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The estimated storage cost saved after the suggestion is applied. The currency is specified by priceUnit.
	//
	// example:
	//
	// 35
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// The current storage capacity. The unit is specified by unit.
	//
	// example:
	//
	// 120
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The estimated amount of accessed data attributed to this storage type under the suggested plan. The unit is specified by suggestedInputAmountUnit.
	//
	// example:
	//
	// 20
	SuggestedInputAmount *float64 `json:"suggestedInputAmount,omitempty" xml:"suggestedInputAmount,omitempty"`
	// The estimated access cost under the suggested plan. The currency is specified by priceUnit.
	//
	// example:
	//
	// 12
	SuggestedInputAmountPrice *float64 `json:"suggestedInputAmountPrice,omitempty" xml:"suggestedInputAmountPrice,omitempty"`
	// The unit of the estimated accessed data amount.
	//
	// example:
	//
	// GB
	SuggestedInputAmountUnit *string `json:"suggestedInputAmountUnit,omitempty" xml:"suggestedInputAmountUnit,omitempty"`
	// The estimated storage cost after the suggested plan is applied. The currency is specified by priceUnit.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// The estimated storage capacity of this storage type after the suggestion is implemented. The unit is specified by suggestedUnit.
	//
	// example:
	//
	// 75
	SuggestedSize *float64 `json:"suggestedSize,omitempty" xml:"suggestedSize,omitempty"`
	// The unit of the estimated storage capacity after the plan is implemented.
	//
	// example:
	//
	// GB
	SuggestedUnit *string `json:"suggestedUnit,omitempty" xml:"suggestedUnit,omitempty"`
	// The summary dimension. standardStorage, lowFreqStorage, and longTermStorage indicate standard, infrequent access, and long-term storage respectively. totalStorage indicates the total.
	//
	// example:
	//
	// standardStorage
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The unit of the current storage capacity.
	//
	// example:
	//
	// GB
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetCostInputAmountPrice() *float64 {
	return s.CostInputAmountPrice
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetInputAmount() *float64 {
	return s.InputAmount
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetInputAmountPrice() *float64 {
	return s.InputAmountPrice
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetInputAmountUnit() *string {
	return s.InputAmountUnit
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedInputAmount() *float64 {
	return s.SuggestedInputAmount
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedInputAmountPrice() *float64 {
	return s.SuggestedInputAmountPrice
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedInputAmountUnit() *string {
	return s.SuggestedInputAmountUnit
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedSize() *float64 {
	return s.SuggestedSize
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetSuggestedUnit() *string {
	return s.SuggestedUnit
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetCostInputAmountPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.CostInputAmountPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetInputAmount(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.InputAmount = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetInputAmountPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.InputAmountPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetInputAmountUnit(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.InputAmountUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetPriceUnit(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetProject(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSavedPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSize(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedInputAmount(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedInputAmount = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedInputAmountPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedInputAmountPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedInputAmountUnit(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedInputAmountUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedSize(v float64) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedSize = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetSuggestedUnit(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.SuggestedUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetType(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) SetUnit(v string) *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionEstimateSummaryResponseBodyDataStorageCostInfoList) Validate() error {
	return dara.Validate(s)
}
