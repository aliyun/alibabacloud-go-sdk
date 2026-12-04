// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetStorageSuggestionByProjectResponseBodyData) *GetStorageSuggestionByProjectResponseBody
	GetData() *GetStorageSuggestionByProjectResponseBodyData
	SetErrorCode(v string) *GetStorageSuggestionByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetStorageSuggestionByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetStorageSuggestionByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetStorageSuggestionByProjectResponseBody
	GetRequestId() *string
}

type GetStorageSuggestionByProjectResponseBody struct {
	// The tiered storage suggestions for tables and partitions, and the pagination information.
	Data *GetStorageSuggestionByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetStorageSuggestionByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionByProjectResponseBody) GetData() *GetStorageSuggestionByProjectResponseBodyData {
	return s.Data
}

func (s *GetStorageSuggestionByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStorageSuggestionByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetStorageSuggestionByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetStorageSuggestionByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStorageSuggestionByProjectResponseBody) SetData(v *GetStorageSuggestionByProjectResponseBodyData) *GetStorageSuggestionByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBody) SetErrorCode(v string) *GetStorageSuggestionByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBody) SetErrorMsg(v string) *GetStorageSuggestionByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBody) SetHttpCode(v int32) *GetStorageSuggestionByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBody) SetRequestId(v string) *GetStorageSuggestionByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStorageSuggestionByProjectResponseBodyData struct {
	// The date to which the statistics apply, in the yyyyMMdd format.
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
	// The page size used in the current query.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tiered storage suggestions at the table or partition level.
	StorageSuggestionInfoList []*GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList `json:"storageSuggestionInfoList,omitempty" xml:"storageSuggestionInfoList,omitempty" type:"Repeated"`
	// The total number of records that meet the filter conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s GetStorageSuggestionByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionByProjectResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetStorageSuggestionByProjectResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionByProjectResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionByProjectResponseBodyData) GetStorageSuggestionInfoList() []*GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	return s.StorageSuggestionInfoList
}

func (s *GetStorageSuggestionByProjectResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetStorageSuggestionByProjectResponseBodyData) SetDate(v string) *GetStorageSuggestionByProjectResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyData) SetPageNumber(v int64) *GetStorageSuggestionByProjectResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyData) SetPageSize(v int64) *GetStorageSuggestionByProjectResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyData) SetStorageSuggestionInfoList(v []*GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) *GetStorageSuggestionByProjectResponseBodyData {
	s.StorageSuggestionInfoList = v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyData) SetTotalCount(v int64) *GetStorageSuggestionByProjectResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyData) Validate() error {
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

type GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList struct {
	// The creation time of the table or partition, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764547200
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The most recent access time recorded, represented as a UNIX timestamp in seconds.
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
	// The estimated storage cost savings after the suggestion is applied. The currency is specified by the priceUnit field.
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
	// The estimated storage cost after the suggested plan is applied. The currency is specified by the priceUnit field.
	//
	// example:
	//
	// 65
	SuggestedPrice *float64 `json:"suggestedPrice,omitempty" xml:"suggestedPrice,omitempty"`
	// The suggested storage type. The valid values are the same as those of the type field.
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
	// The current storage type. Valid values: standardStorage (standard storage), lowFreqStorage (low-frequency storage), and longTermStorage (long-term storage).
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

func (s GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetLastAccessTime() *int64 {
	return s.LastAccessTime
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetPrice() *float64 {
	return s.Price
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetProject() *string {
	return s.Project
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetSize() *float64 {
	return s.Size
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetSuggestedPrice() *float64 {
	return s.SuggestedPrice
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetSuggestedType() *string {
	return s.SuggestedType
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) GetUnit() *string {
	return s.Unit
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetCreateTime(v int64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.CreateTime = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetLastAccessTime(v int64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.LastAccessTime = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetPartition(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetPrice(v float64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Price = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetPriceUnit(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.PriceUnit = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetProject(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Project = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetSavedPrice(v float64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.SavedPrice = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetSchema(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetSize(v float64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Size = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetSuggestedPrice(v float64) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedPrice = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetSuggestedType(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.SuggestedType = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetTable(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetType(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) SetUnit(v string) *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList {
	s.Unit = &v
	return s
}

func (s *GetStorageSuggestionByProjectResponseBodyDataStorageSuggestionInfoList) Validate() error {
	return dara.Validate(s)
}
