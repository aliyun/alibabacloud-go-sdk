// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionResponseBodyData) *GetStorageSuggestionResponseBody
	GetData() *GetStorageSuggestionResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionResponseBody struct {
	// The project-level tiered storage suggestions and pagination information.
	Data *GetStorageSuggestionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetStorageSuggestionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionResponseBody) GetData() *GetStorageSuggestionResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionResponseBody) SetData(v *GetStorageSuggestionResponseBodyData) *GetStorageSuggestionResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionResponseBody) SetErrorCode(v string) *GetStorageSuggestionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionResponseBody) SetErrorMsg(v string) *GetStorageSuggestionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionResponseBody) SetHttpCode(v int32) *GetStorageSuggestionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionResponseBody) SetRequestId(v string) *GetStorageSuggestionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionResponseBodyData struct {
	// The date corresponding to the statistical data, in the yyyyMMdd format.
	//
	// example:
	//
	// 20260101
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
	// The list of suggestions aggregated by project. Each record corresponds to a project.
	StorageSuggestionInfoList []*GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList `json:"storageSuggestionInfoList,omitempty" xml:"storageSuggestionInfoList,omitempty" type:"Repeated"`
	// The total number of records that meet the filter conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetStorageSuggestionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionResponseBodyData) GetStorageSuggestionInfoList() []*GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	return s.StorageSuggestionInfoList
}

func (s *GetStorageSuggestionResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetStorageSuggestionResponseBodyData) SetDate(v string) *GetStorageSuggestionResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyData) SetPageNumber(v int64) *GetStorageSuggestionResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyData) SetPageSize(v int64) *GetStorageSuggestionResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyData) SetStorageSuggestionInfoList(v []*GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) *GetStorageSuggestionResponseBodyData {
	s.StorageSuggestionInfoList = v
	return s
}

func (s *GetStorageSuggestionResponseBodyData) SetTotalCount(v int64) *GetStorageSuggestionResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyData) Validate() error {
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

type GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	LastAccessTime *int64 `json:"lastAccessTime,omitempty" xml:"lastAccessTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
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
	// The name of the MaxCompute project to which the table belongs.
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
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// The estimated storage cost after the suggested plan is applied. The currency is specified by priceUnit.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	SuggestedType *string `json:"suggestedType,omitempty" xml:"suggestedType,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetSuggestedType() *string {
	return s.SuggestedType
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetCreateTime(v int64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.CreateTime = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetLastAccessTime(v int64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.LastAccessTime = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetPartition(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetPrice(v float64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetPriceUnit(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetProject(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetSavedPrice(v float64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetSchema(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetSize(v float64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetSuggestedType(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedType = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetTable(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetType(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) SetUnit(v string) *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionResponseBodyDataStorageSuggestionInfoList) Validate() error {
	return dara.Validate(s)
}
