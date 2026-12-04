// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *GetStorageSuggestionByProjectRequest
	GetAscOrder() *bool
	SetOrderColumn(v string) *GetStorageSuggestionByProjectRequest
	GetOrderColumn() *string
	SetPageNumber(v int64) *GetStorageSuggestionByProjectRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *GetStorageSuggestionByProjectRequest
	GetPageSize() *int64
	SetPartition(v string) *GetStorageSuggestionByProjectRequest
	GetPartition() *string
	SetRegion(v string) *GetStorageSuggestionByProjectRequest
	GetRegion() *string
	SetSchema(v string) *GetStorageSuggestionByProjectRequest
	GetSchema() *string
	SetSuggestType(v string) *GetStorageSuggestionByProjectRequest
	GetSuggestType() *string
	SetTable(v string) *GetStorageSuggestionByProjectRequest
	GetTable() *string
	SetTenantId(v string) *GetStorageSuggestionByProjectRequest
	GetTenantId() *string
	SetType(v string) *GetStorageSuggestionByProjectRequest
	GetType() *string
}

type GetStorageSuggestionByProjectRequest struct {
	// Specifies whether to sort the results in ascending order by the specified field. Default value: false, which indicates descending order.
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The sort field. Valid values: size, price, suggestedPrice, savedPrice, lastAccessTime, and createTime. Default value: savedPrice.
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
	// The suggested storage type. Valid values: standard (standard storage), lowfrequency (low-frequency storage), and longterm (long-term storage).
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
	// The current storage type. Valid values: standard (standard storage), lowfrequency (low-frequency storage), and longterm (long-term storage).
	//
	// example:
	//
	// standard
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetStorageSuggestionByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionByProjectRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *GetStorageSuggestionByProjectRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *GetStorageSuggestionByProjectRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetStorageSuggestionByProjectRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetStorageSuggestionByProjectRequest) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionByProjectRequest) GetRegion() *string {
	return s.Region
}

func (s *GetStorageSuggestionByProjectRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionByProjectRequest) GetSuggestType() *string {
	return s.SuggestType
}

func (s *GetStorageSuggestionByProjectRequest) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionByProjectRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetStorageSuggestionByProjectRequest) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionByProjectRequest) SetAscOrder(v bool) *GetStorageSuggestionByProjectRequest {
	s.AscOrder = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetOrderColumn(v string) *GetStorageSuggestionByProjectRequest {
	s.OrderColumn = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetPageNumber(v int64) *GetStorageSuggestionByProjectRequest {
	s.PageNumber = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetPageSize(v int64) *GetStorageSuggestionByProjectRequest {
	s.PageSize = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetPartition(v string) *GetStorageSuggestionByProjectRequest {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetRegion(v string) *GetStorageSuggestionByProjectRequest {
	s.Region = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetSchema(v string) *GetStorageSuggestionByProjectRequest {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetSuggestType(v string) *GetStorageSuggestionByProjectRequest {
	s.SuggestType = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetTable(v string) *GetStorageSuggestionByProjectRequest {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetTenantId(v string) *GetStorageSuggestionByProjectRequest {
	s.TenantId = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) SetType(v string) *GetStorageSuggestionByProjectRequest {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionByProjectRequest) Validate() error {
	return dara.Validate(s)
}
