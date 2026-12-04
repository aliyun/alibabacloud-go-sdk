// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionEstimateInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *GetStorageSuggestionEstimateInfoRequest
	GetAscOrder() *bool
	SetDayToLongTerm(v int32) *GetStorageSuggestionEstimateInfoRequest
	GetDayToLongTerm() *int32
	SetDayToLowFrequency(v int32) *GetStorageSuggestionEstimateInfoRequest
	GetDayToLowFrequency() *int32
	SetOrderColumn(v string) *GetStorageSuggestionEstimateInfoRequest
	GetOrderColumn() *string
	SetPageNumber(v int64) *GetStorageSuggestionEstimateInfoRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *GetStorageSuggestionEstimateInfoRequest
	GetPageSize() *int64
	SetPartition(v string) *GetStorageSuggestionEstimateInfoRequest
	GetPartition() *string
	SetRegion(v string) *GetStorageSuggestionEstimateInfoRequest
	GetRegion() *string
	SetSchema(v string) *GetStorageSuggestionEstimateInfoRequest
	GetSchema() *string
	SetSuggestType(v string) *GetStorageSuggestionEstimateInfoRequest
	GetSuggestType() *string
	SetTable(v string) *GetStorageSuggestionEstimateInfoRequest
	GetTable() *string
	SetTenantId(v string) *GetStorageSuggestionEstimateInfoRequest
	GetTenantId() *string
	SetType(v string) *GetStorageSuggestionEstimateInfoRequest
	GetType() *string
}

type GetStorageSuggestionEstimateInfoRequest struct {
	// Specifies whether to sort the results in ascending order based on the specified field. Default value: false, which indicates descending order.
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The number of days of inactivity before data is transitioned to long-term storage. A value of -1 indicates that this rule is disabled. At least one rule must be enabled for estimation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 180
	DayToLongTerm *int32 `json:"dayToLongTerm,omitempty" xml:"dayToLongTerm,omitempty"`
	// The number of days of inactivity before data is transitioned to infrequent access storage. A value of -1 indicates that this rule is disabled. If both rules are enabled, the long-term threshold must be greater than the infrequent access threshold.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30
	DayToLowFrequency *int32 `json:"dayToLowFrequency,omitempty" xml:"dayToLowFrequency,omitempty"`
	// The field used for sorting. Valid values: size, price, suggestedPrice, savedPrice, lastAccessTime, createTime, inputAmount, inputAmountFrequency, inputAmountPrice, suggestedInputAmountPrice, inputAmountCostPrice, and totalSavedPrice. Default value: savedPrice.
	//
	// example:
	//
	// savedPrice
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of records to return per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The partition name or partition expression prefix. If omitted, all partitions are queried.
	//
	// example:
	//
	// ds=20260101
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
	// The MaxCompute region ID. If omitted, the region in the request context is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The schema to which the table belongs. Default value: default.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The recommended storage type. Valid values: standard, lowfrequency, and longterm.
	//
	// example:
	//
	// lowfrequency
	SuggestType *string `json:"suggestType,omitempty" xml:"suggestType,omitempty"`
	// The table name prefix. If omitted, all tables are queried.
	//
	// example:
	//
	// sales
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant in the request context is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The current storage type. Valid values: standard, lowfrequency, and longterm.
	//
	// example:
	//
	// standard
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetStorageSuggestionEstimateInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionEstimateInfoRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetDayToLongTerm() *int32 {
	return s.DayToLongTerm
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetDayToLowFrequency() *int32 {
	return s.DayToLowFrequency
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetSuggestType() *string {
	return s.SuggestType
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionEstimateInfoRequest) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetAscOrder(v bool) *GetStorageSuggestionEstimateInfoRequest {
	s.AscOrder = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetDayToLongTerm(v int32) *GetStorageSuggestionEstimateInfoRequest {
	s.DayToLongTerm = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetDayToLowFrequency(v int32) *GetStorageSuggestionEstimateInfoRequest {
	s.DayToLowFrequency = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetOrderColumn(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.OrderColumn = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetPageNumber(v int64) *GetStorageSuggestionEstimateInfoRequest {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetPageSize(v int64) *GetStorageSuggestionEstimateInfoRequest {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetPartition(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetRegion(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetSchema(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetSuggestType(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.SuggestType = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetTable(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetTenantId(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) SetType(v string) *GetStorageSuggestionEstimateInfoRequest {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionEstimateInfoRequest) Validate() error {
	return dara.Validate(s)
}
