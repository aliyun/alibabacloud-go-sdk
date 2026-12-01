// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateSource(v string) *ListTemplatesRequest
	GetCreateSource() *string
	SetKeyword(v string) *ListTemplatesRequest
	GetKeyword() *string
	SetPageNo(v int64) *ListTemplatesRequest
	GetPageNo() *int64
	SetPageSize(v int64) *ListTemplatesRequest
	GetPageSize() *int64
	SetSortType(v string) *ListTemplatesRequest
	GetSortType() *string
	SetStatus(v string) *ListTemplatesRequest
	GetStatus() *string
	SetType(v string) *ListTemplatesRequest
	GetType() *string
}

type ListTemplatesRequest struct {
	// The creation source.
	//
	// example:
	//
	// OpenAPI
	CreateSource *string `json:"CreateSource,omitempty" xml:"CreateSource,omitempty"`
	// The search keyword. You can search by template ID and title.
	//
	// example:
	//
	// ****20b48fb04483915d4f2cd8ac****
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// example:
	//
	// 1
	PageNo *int64 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sort parameter. By default, templates are sorted in descending order of creation time.
	//
	// example:
	//
	// CreationTime:Desc
	SortType *string `json:"SortType,omitempty" xml:"SortType,omitempty"`
	// The template status.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The templatetype.
	//
	// example:
	//
	// Timeline
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListTemplatesRequest) GetCreateSource() *string {
	return s.CreateSource
}

func (s *ListTemplatesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListTemplatesRequest) GetPageNo() *int64 {
	return s.PageNo
}

func (s *ListTemplatesRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListTemplatesRequest) GetSortType() *string {
	return s.SortType
}

func (s *ListTemplatesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTemplatesRequest) GetType() *string {
	return s.Type
}

func (s *ListTemplatesRequest) SetCreateSource(v string) *ListTemplatesRequest {
	s.CreateSource = &v
	return s
}

func (s *ListTemplatesRequest) SetKeyword(v string) *ListTemplatesRequest {
	s.Keyword = &v
	return s
}

func (s *ListTemplatesRequest) SetPageNo(v int64) *ListTemplatesRequest {
	s.PageNo = &v
	return s
}

func (s *ListTemplatesRequest) SetPageSize(v int64) *ListTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListTemplatesRequest) SetSortType(v string) *ListTemplatesRequest {
	s.SortType = &v
	return s
}

func (s *ListTemplatesRequest) SetStatus(v string) *ListTemplatesRequest {
	s.Status = &v
	return s
}

func (s *ListTemplatesRequest) SetType(v string) *ListTemplatesRequest {
	s.Type = &v
	return s
}

func (s *ListTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
