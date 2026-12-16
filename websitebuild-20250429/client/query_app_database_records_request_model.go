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
	BizId                  *string                  `json:"BizId,omitempty" xml:"BizId,omitempty"`
	Cursor                 map[string]interface{}   `json:"Cursor,omitempty" xml:"Cursor,omitempty"`
	Filters                []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	Include                []*string                `json:"Include,omitempty" xml:"Include,omitempty" type:"Repeated"`
	IncludeDeleted         *bool                    `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	IncludeDeletedChildren *bool                    `json:"IncludeDeletedChildren,omitempty" xml:"IncludeDeletedChildren,omitempty"`
	NeedTotal              *bool                    `json:"NeedTotal,omitempty" xml:"NeedTotal,omitempty"`
	OrderBy                []map[string]interface{} `json:"OrderBy,omitempty" xml:"OrderBy,omitempty" type:"Repeated"`
	Page                   *int32                   `json:"Page,omitempty" xml:"Page,omitempty"`
	PageSize               *int32                   `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	PaginationMode         *string                  `json:"PaginationMode,omitempty" xml:"PaginationMode,omitempty"`
	Select                 []*string                `json:"Select,omitempty" xml:"Select,omitempty" type:"Repeated"`
	Table                  *string                  `json:"Table,omitempty" xml:"Table,omitempty"`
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
