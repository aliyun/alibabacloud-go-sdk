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
	// The business ID of the target site. Specify a site that the current account has permissions to manage and that has standard CMS initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The cursor object that consists of UpdatedAt and Id.
	CursorShrink *string `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	// The array of filters.
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The array of relations to expand.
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
	// Specifies whether to calculate the total number of records that meet the filter conditions. By default, standard pagination calculates the total number, whereas cursor pagination does not.
	//
	// example:
	//
	// true
	NeedTotal *bool `json:"NeedTotal,omitempty" xml:"NeedTotal,omitempty"`
	// The sort array.
	OrderByShrink *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The page number for standard pagination. The value starts from 1.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of records per page. Default value: 20. The maximum value is 200 for standard pagination and 500 for cursor pagination.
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
	// The array of public API field projections.
	SelectShrink *string `json:"Select,omitempty" xml:"Select,omitempty"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products represents items.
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
