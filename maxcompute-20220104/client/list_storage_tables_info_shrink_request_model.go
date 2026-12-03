// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStorageTablesInfoShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *ListStorageTablesInfoShrinkRequest
	GetAscOrder() *bool
	SetDate(v string) *ListStorageTablesInfoShrinkRequest
	GetDate() *string
	SetOrderColumn(v string) *ListStorageTablesInfoShrinkRequest
	GetOrderColumn() *string
	SetPageNumber(v int64) *ListStorageTablesInfoShrinkRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListStorageTablesInfoShrinkRequest
	GetPageSize() *int64
	SetRecentDays(v int32) *ListStorageTablesInfoShrinkRequest
	GetRecentDays() *int32
	SetRegion(v string) *ListStorageTablesInfoShrinkRequest
	GetRegion() *string
	SetSchema(v string) *ListStorageTablesInfoShrinkRequest
	GetSchema() *string
	SetTablePrefix(v string) *ListStorageTablesInfoShrinkRequest
	GetTablePrefix() *string
	SetTenantId(v string) *ListStorageTablesInfoShrinkRequest
	GetTenantId() *string
	SetTypesShrink(v string) *ListStorageTablesInfoShrinkRequest
	GetTypesShrink() *string
}

type ListStorageTablesInfoShrinkRequest struct {
	// Specifies whether to sort the results in ascending order when orderColumn is specified. A value of true indicates ascending order, and a value of false indicates descending order. Default value: false.
	//
	// example:
	//
	// false
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The statistical snapshot date. The format is yyyyMMdd. The date must be earlier than the current day.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20251125
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The field used for sorting. Valid values: totalStorageFileCount, totalStorage, standardStorageFileCount, standardStorage, longTermStorageFileCount, longTermStorage, lowFreqStorageFileCount, lowFreqStorage, totalFrequency, and totalInputAmount. If this parameter is not specified, no sorting is applied.
	//
	// example:
	//
	// totalStorage
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100. If the value exceeds 100, it is processed as 100.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The number of days to look back for calculating the total storage change rate. The value must be greater than 0. Default value: 1. For example, a value of 7 indicates that the storage usage on the statistical date is compared with the snapshot from 7 days ago.
	//
	// example:
	//
	// 7
	RecentDays *int32 `json:"recentDays,omitempty" xml:"recentDays,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the schema to query. If this parameter is not specified, the default schema is queried.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The table name prefix used to filter tables by name. For example, sales matches tables whose names start with sales.
	//
	// example:
	//
	// sales
	TablePrefix *string `json:"tablePrefix,omitempty" xml:"tablePrefix,omitempty"`
	// The tenant ID. You can view the tenant ID by logging on to the MaxCompute console and choosing **Tenant Management*	- > **Tenant Properties*	- in the left-side navigation pane.
	//
	// example:
	//
	// 28074710977****
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The storage type filter. Valid values:
	//
	// - standardStorage: standard storage
	//
	// - lowFreqStorage: infrequent access storage
	//
	// - longTermStorage: long-term storage
	//
	// - mixedStorage: mixed storage
	//
	// If this parameter is not specified, tables are not filtered by storage type.
	TypesShrink *string `json:"types,omitempty" xml:"types,omitempty"`
}

func (s ListStorageTablesInfoShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListStorageTablesInfoShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListStorageTablesInfoShrinkRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *ListStorageTablesInfoShrinkRequest) GetDate() *string {
	return s.Date
}

func (s *ListStorageTablesInfoShrinkRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *ListStorageTablesInfoShrinkRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListStorageTablesInfoShrinkRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListStorageTablesInfoShrinkRequest) GetRecentDays() *int32 {
	return s.RecentDays
}

func (s *ListStorageTablesInfoShrinkRequest) GetRegion() *string {
	return s.Region
}

func (s *ListStorageTablesInfoShrinkRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListStorageTablesInfoShrinkRequest) GetTablePrefix() *string {
	return s.TablePrefix
}

func (s *ListStorageTablesInfoShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListStorageTablesInfoShrinkRequest) GetTypesShrink() *string {
	return s.TypesShrink
}

func (s *ListStorageTablesInfoShrinkRequest) SetAscOrder(v bool) *ListStorageTablesInfoShrinkRequest {
	s.AscOrder = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetDate(v string) *ListStorageTablesInfoShrinkRequest {
	s.Date = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetOrderColumn(v string) *ListStorageTablesInfoShrinkRequest {
	s.OrderColumn = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetPageNumber(v int64) *ListStorageTablesInfoShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetPageSize(v int64) *ListStorageTablesInfoShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetRecentDays(v int32) *ListStorageTablesInfoShrinkRequest {
	s.RecentDays = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetRegion(v string) *ListStorageTablesInfoShrinkRequest {
	s.Region = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetSchema(v string) *ListStorageTablesInfoShrinkRequest {
	s.Schema = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetTablePrefix(v string) *ListStorageTablesInfoShrinkRequest {
	s.TablePrefix = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetTenantId(v string) *ListStorageTablesInfoShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) SetTypesShrink(v string) *ListStorageTablesInfoShrinkRequest {
	s.TypesShrink = &v
	return s
}

func (s *ListStorageTablesInfoShrinkRequest) Validate() error {
	return dara.Validate(s)
}
