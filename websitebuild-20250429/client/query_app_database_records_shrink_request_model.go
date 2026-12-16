// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAppDatabaseRecordsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetBizId() *string
	SetCursorShrink(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetCursorShrink() *string
	SetFiltersShrink(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetFiltersShrink() *string
	SetIncludeShrink(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetIncludeShrink() *string
	SetIncludeDeleted(v bool) *QueryAppDatabaseRecordsShrinkRequest
	GetIncludeDeleted() *bool
	SetIncludeDeletedChildren(v bool) *QueryAppDatabaseRecordsShrinkRequest
	GetIncludeDeletedChildren() *bool
	SetNeedTotal(v bool) *QueryAppDatabaseRecordsShrinkRequest
	GetNeedTotal() *bool
	SetOrderByShrink(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetOrderByShrink() *string
	SetPage(v int32) *QueryAppDatabaseRecordsShrinkRequest
	GetPage() *int32
	SetPageSize(v int32) *QueryAppDatabaseRecordsShrinkRequest
	GetPageSize() *int32
	SetPaginationMode(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetPaginationMode() *string
	SetSelectShrink(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetSelectShrink() *string
	SetTable(v string) *QueryAppDatabaseRecordsShrinkRequest
	GetTable() *string
}

type QueryAppDatabaseRecordsShrinkRequest struct {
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
	CursorShrink *string `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	// The list of filter conditions. Each condition specifies a field (Field), an operator (Op), and a comparison value (Value).
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The associated data to return simultaneously. For products, you can expand product_skus and product_category_links.
	IncludeShrink *string `json:"Include,omitempty" xml:"Include,omitempty"`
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
	OrderByShrink *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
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
	SelectShrink *string `json:"Select,omitempty" xml:"Select,omitempty"`
	// The name of the site content table. Use lowercase table names. The available options depend on the operation. For example, products represents commodities.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s QueryAppDatabaseRecordsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryAppDatabaseRecordsShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetCursorShrink() *string {
	return s.CursorShrink
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetFiltersShrink() *string {
	return s.FiltersShrink
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetIncludeShrink() *string {
	return s.IncludeShrink
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetIncludeDeletedChildren() *bool {
	return s.IncludeDeletedChildren
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetNeedTotal() *bool {
	return s.NeedTotal
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetOrderByShrink() *string {
	return s.OrderByShrink
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetPage() *int32 {
	return s.Page
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetPaginationMode() *string {
	return s.PaginationMode
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetSelectShrink() *string {
	return s.SelectShrink
}

func (s *QueryAppDatabaseRecordsShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetBizId(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.BizId = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetCursorShrink(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.CursorShrink = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetFiltersShrink(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.FiltersShrink = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetIncludeShrink(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.IncludeShrink = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetIncludeDeleted(v bool) *QueryAppDatabaseRecordsShrinkRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetIncludeDeletedChildren(v bool) *QueryAppDatabaseRecordsShrinkRequest {
	s.IncludeDeletedChildren = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetNeedTotal(v bool) *QueryAppDatabaseRecordsShrinkRequest {
	s.NeedTotal = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetOrderByShrink(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.OrderByShrink = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetPage(v int32) *QueryAppDatabaseRecordsShrinkRequest {
	s.Page = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetPageSize(v int32) *QueryAppDatabaseRecordsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetPaginationMode(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.PaginationMode = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetSelectShrink(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.SelectShrink = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) SetTable(v string) *QueryAppDatabaseRecordsShrinkRequest {
	s.Table = &v
	return s
}

func (s *QueryAppDatabaseRecordsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
