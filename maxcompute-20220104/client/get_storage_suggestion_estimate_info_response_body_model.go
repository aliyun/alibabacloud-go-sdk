// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionEstimateInfoResponseBodyData) *GetStorageSuggestionEstimateInfoResponseBody
	GetData() *GetStorageSuggestionEstimateInfoResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionEstimateInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionEstimateInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionEstimateInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionEstimateInfoResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionEstimateInfoResponseBody struct {
	// The estimation results for tables and partitions. If the calculation is in progress, the comment field is returned.
	Data *GetStorageSuggestionEstimateInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. You can provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetStorageSuggestionEstimateInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) GetData() *GetStorageSuggestionEstimateInfoResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) SetData(v *GetStorageSuggestionEstimateInfoResponseBodyData) *GetStorageSuggestionEstimateInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) SetErrorCode(v string) *GetStorageSuggestionEstimateInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) SetErrorMsg(v string) *GetStorageSuggestionEstimateInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) SetHttpCode(v int32) *GetStorageSuggestionEstimateInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) SetRequestId(v string) *GetStorageSuggestionEstimateInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionEstimateInfoResponseBodyData struct {
	// The prompt returned when the estimation is not yet complete. After receiving this prompt, you can perform a parameter query later with the original parameters.
	//
	// example:
	//
	// Storage cost estimation in progress
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The date to which the estimation results belong, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260102
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The actual page number of the current query. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The page size used for the current query.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The list of estimated storage and access costs for tables or partitions.
	StorageSuggestionInfoList []*GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList `json:"storageSuggestionInfoList,omitempty" xml:"storageSuggestionInfoList,omitempty" type:"Repeated"`
	// The total number of records that meet the filtering conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetStorageSuggestionEstimateInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetStorageSuggestionInfoList() []*GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	return s.StorageSuggestionInfoList
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetComment(v string) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetDate(v string) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetPageNumber(v int64) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetPageSize(v int64) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetStorageSuggestionInfoList(v []*GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.StorageSuggestionInfoList = v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) SetTotalCount(v int64) *GetStorageSuggestionEstimateInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyData) Validate() error {
	if s.StorageSuggestionInfoList != nil {
		for _, item := range s.StorageSuggestionInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList struct {
	// The creation time of the table or partition, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764547200
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The difference in access cost caused by the plan change. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 4
	InputAmountCostPrice *float64 `json:"inputAmountCostPrice,omitempty" xml:"inputAmountCostPrice,omitempty"`
	// The access cost under the current plan. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 8
	InputAmountPrice *float64 `json:"inputAmountPrice,omitempty" xml:"inputAmountPrice,omitempty"`
	// The estimated access cost after the storage type is changed. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 12
	InputAmountSuggestedPrice *float64 `json:"inputAmountSuggestedPrice,omitempty" xml:"inputAmountSuggestedPrice,omitempty"`
	// The most recent recorded access time, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1767225600
	LastAccessTime *int64 `json:"lastAccessTime,omitempty" xml:"lastAccessTime,omitempty"`
	// The partition expression. This field may not be returned for table-level records.
	//
	// example:
	//
	// ds=20260101
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
	// The current storage cost. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 100
	Price *float64 `json:"price,omitempty" xml:"price,omitempty"`
	// The currency of the cost. RMB indicates Chinese yuan, and DOLLAR indicates US dollar.
	//
	// example:
	//
	// RMB
	PriceUnit *string `json:"priceUnit,omitempty" xml:"priceUnit,omitempty"`
	// The name of the MaxCompute project to which the table belongs.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The estimated storage cost savings after the recommendation is applied. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 35
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The current storage volume. The unit is specified by the unit field.
	//
	// example:
	//
	// 120
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The estimated storage cost after the recommended plan is applied. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// The recommended storage type. The valid values are the same as those of the type field.
	//
	// example:
	//
	// lowFreqStorage
	SuggestedType *string `json:"suggestedType,omitempty" xml:"suggestedType,omitempty"`
	// The table name.
	//
	// example:
	//
	// sales_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The number of accesses within the statistical window.
	//
	// example:
	//
	// 12
	TotalFrequency *int64 `json:"totalFrequency,omitempty" xml:"totalFrequency,omitempty"`
	// The volume of accessed data within the statistical window. The unit is specified by the totalInputAmountUnit field.
	//
	// example:
	//
	// 24
	TotalInputAmount *float64 `json:"totalInputAmount,omitempty" xml:"totalInputAmount,omitempty"`
	// The unit of the accessed data volume.
	//
	// example:
	//
	// GB
	TotalInputAmountUnit *string `json:"totalInputAmountUnit,omitempty" xml:"totalInputAmountUnit,omitempty"`
	// The estimated total cost savings after accounting for changes in both storage and access costs. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 31
	TotalSavedPrice *float64 `json:"totalSavedPrice,omitempty" xml:"totalSavedPrice,omitempty"`
	// The current storage type. Valid values: standardStorage (standard storage), lowFreqStorage (infrequent access storage), and longTermStorage (long-term storage).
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

func (s GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetInputAmountCostPrice() *float64 {
	return s.InputAmountCostPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetInputAmountPrice() *float64 {
	return s.InputAmountPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetInputAmountSuggestedPrice() *float64 {
	return s.InputAmountSuggestedPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetSuggestedType() *string {
	return s.SuggestedType
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetTotalFrequency() *int64 {
	return s.TotalFrequency
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetTotalInputAmount() *float64 {
	return s.TotalInputAmount
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetTotalInputAmountUnit() *string {
	return s.TotalInputAmountUnit
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetTotalSavedPrice() *float64 {
	return s.TotalSavedPrice
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetCreateTime(v int64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.CreateTime = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetInputAmountCostPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.InputAmountCostPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetInputAmountPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.InputAmountPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetInputAmountSuggestedPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.InputAmountSuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetLastAccessTime(v int64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.LastAccessTime = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetPartition(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetPriceUnit(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetProject(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetSavedPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetSchema(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetSize(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetSuggestedType(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedType = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetTable(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetTotalFrequency(v int64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.TotalFrequency = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetTotalInputAmount(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.TotalInputAmount = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetTotalInputAmountUnit(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.TotalInputAmountUnit = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetTotalSavedPrice(v float64) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.TotalSavedPrice = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetType(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) SetUnit(v string) *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoResponseBodyDataStorageSuggestionInfoList) Validate() error {
	return dara.Validate(s)
}
