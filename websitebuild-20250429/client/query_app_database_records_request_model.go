// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAppDatabaseRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *QueryAppDatabaseRecordsRequest
	GetBizId() *string
	SetCursor(v map[string]interface{}) *QueryAppDatabaseRecordsRequest
	GetCursor() map[string]interface{}
	SetFilters(v []map[string]interface{}) *QueryAppDatabaseRecordsRequest
	GetFilters() []map[string]interface{}
	SetInclude(v []*string) *QueryAppDatabaseRecordsRequest
	GetInclude() []*string
	SetIncludeDeleted(v bool) *QueryAppDatabaseRecordsRequest
	GetIncludeDeleted() *bool
	SetIncludeDeletedChildren(v bool) *QueryAppDatabaseRecordsRequest
	GetIncludeDeletedChildren() *bool
	SetNeedTotal(v bool) *QueryAppDatabaseRecordsRequest
	GetNeedTotal() *bool
	SetOrderBy(v []map[string]interface{}) *QueryAppDatabaseRecordsRequest
	GetOrderBy() []map[string]interface{}
	SetPage(v int32) *QueryAppDatabaseRecordsRequest
	GetPage() *int32
	SetPageSize(v int32) *QueryAppDatabaseRecordsRequest
	GetPageSize() *int32
	SetPaginationMode(v string) *QueryAppDatabaseRecordsRequest
	GetPaginationMode() *string
	SetSelect(v []*string) *QueryAppDatabaseRecordsRequest
	GetSelect() []*string
	SetTable(v string) *QueryAppDatabaseRecordsRequest
	GetTable() *string
}

type QueryAppDatabaseRecordsRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and that has initialized the standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The starting point for cursor-based pagination. Do not pass this parameter for the first query. For subsequent queries, pass the NextCursor value from the previous page as is, retaining six decimal places for the UTC time.
	//
	// example:
	//
	// {"UpdatedAt":"2026-12-15T08:30:20.123456Z","Id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21"}
	Cursor map[string]interface{} `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	// The list of filter conditions. Each condition specifies a field (Field), an operator (Op), and a comparison value (Value).
	Filters []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The associated data to return simultaneously. For products, you can expand product_skus and product_category_links.
	Include []*string `json:"Include,omitempty" xml:"Include,omitempty" type:"Repeated"`
	// Specifies whether to include soft-deleted primary records. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeleted *bool `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	// Specifies whether to include soft-deleted child records when expanding associated data. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeletedChildren *bool `json:"IncludeDeletedChildren,omitempty" xml:"IncludeDeletedChildren,omitempty"`
	// Specifies whether to count the total number of records that meet the conditions. Standard pagination counts the total by default, while cursor-based pagination does not.
	//
	// example:
	//
	// true
	NeedTotal *bool `json:"NeedTotal,omitempty" xml:"NeedTotal,omitempty"`
	// The sorting rules for standard paging. The Direction parameter can be set to asc or desc. Cursor-based paging is fixed in ascending order by update time and primary key.
	OrderBy []map[string]interface{} `json:"OrderBy,omitempty" xml:"OrderBy,omitempty" type:"Repeated"`
	// The page number for standard pagination. Pages start from 1.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of records per page. Default value: 20. Standard pagination supports up to 200 records per page, and cursor-based pagination supports up to 500 records per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The pagination mode. offset queries by page number, and cursor queries by cursor. Default value: offset.
	//
	// example:
	//
	// offset
	PaginationMode *string `json:"PaginationMode,omitempty" xml:"PaginationMode,omitempty"`
	// The list of field names to return. When synchronizing records with versions, we recommend including id, revision, and updated_at.
	Select []*string `json:"Select,omitempty" xml:"Select,omitempty" type:"Repeated"`
	// The name of the site content table. Use lowercase table names. The available options depend on the operation. For example, products represents commodities.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s QueryAppDatabaseRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryAppDatabaseRecordsRequest) GoString() string {
	return s.String()
}

func (s *QueryAppDatabaseRecordsRequest) GetBizId() *string {
	return s.BizId
}

func (s *QueryAppDatabaseRecordsRequest) GetCursor() map[string]interface{} {
	return s.Cursor
}

func (s *QueryAppDatabaseRecordsRequest) GetFilters() []map[string]interface{} {
	return s.Filters
}

func (s *QueryAppDatabaseRecordsRequest) GetInclude() []*string {
	return s.Include
}

func (s *QueryAppDatabaseRecordsRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *QueryAppDatabaseRecordsRequest) GetIncludeDeletedChildren() *bool {
	return s.IncludeDeletedChildren
}

func (s *QueryAppDatabaseRecordsRequest) GetNeedTotal() *bool {
	return s.NeedTotal
}

func (s *QueryAppDatabaseRecordsRequest) GetOrderBy() []map[string]interface{} {
	return s.OrderBy
}

func (s *QueryAppDatabaseRecordsRequest) GetPage() *int32 {
	return s.Page
}

func (s *QueryAppDatabaseRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryAppDatabaseRecordsRequest) GetPaginationMode() *string {
	return s.PaginationMode
}

func (s *QueryAppDatabaseRecordsRequest) GetSelect() []*string {
	return s.Select
}

func (s *QueryAppDatabaseRecordsRequest) GetTable() *string {
	return s.Table
}

func (s *QueryAppDatabaseRecordsRequest) SetBizId(v string) *QueryAppDatabaseRecordsRequest {
	s.BizId = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetCursor(v map[string]interface{}) *QueryAppDatabaseRecordsRequest {
	s.Cursor = v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetFilters(v []map[string]interface{}) *QueryAppDatabaseRecordsRequest {
	s.Filters = v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetInclude(v []*string) *QueryAppDatabaseRecordsRequest {
	s.Include = v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetIncludeDeleted(v bool) *QueryAppDatabaseRecordsRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetIncludeDeletedChildren(v bool) *QueryAppDatabaseRecordsRequest {
	s.IncludeDeletedChildren = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetNeedTotal(v bool) *QueryAppDatabaseRecordsRequest {
	s.NeedTotal = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetOrderBy(v []map[string]interface{}) *QueryAppDatabaseRecordsRequest {
	s.OrderBy = v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetPage(v int32) *QueryAppDatabaseRecordsRequest {
	s.Page = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetPageSize(v int32) *QueryAppDatabaseRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetPaginationMode(v string) *QueryAppDatabaseRecordsRequest {
	s.PaginationMode = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetSelect(v []*string) *QueryAppDatabaseRecordsRequest {
	s.Select = v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) SetTable(v string) *QueryAppDatabaseRecordsRequest {
	s.Table = &v
	return s
}

func (s *QueryAppDatabaseRecordsRequest) Validate() error {
	return dara.Validate(s)
}
