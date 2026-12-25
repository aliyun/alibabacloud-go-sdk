// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCategoryMountedTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v int64) *ListCategoryMountedTablesRequest
	GetCategoryId() *int64
	SetDbId(v int32) *ListCategoryMountedTablesRequest
	GetDbId() *int32
	SetOffset(v int32) *ListCategoryMountedTablesRequest
	GetOffset() *int32
	SetSize(v int32) *ListCategoryMountedTablesRequest
	GetSize() *int32
	SetTid(v int64) *ListCategoryMountedTablesRequest
	GetTid() *int64
}

type ListCategoryMountedTablesRequest struct {
	// The category ID. Typically, set this parameter to L1. The response recursively includes all mounted tables under this category and its descendant categories.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The database ID used to filter results. This parameter is optional.
	//
	// example:
	//
	// 66317185
	DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The pagination offset. Default value: 0.
	//
	// example:
	//
	// 0
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The number of entries per page. Default value: 100. Maximum value: 500.
	//
	// example:
	//
	// 100
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The tenant ID.
	//
	// > Move the pointer over the profile picture in the upper-right corner of the console to view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 10****
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListCategoryMountedTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCategoryMountedTablesRequest) GoString() string {
	return s.String()
}

func (s *ListCategoryMountedTablesRequest) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *ListCategoryMountedTablesRequest) GetDbId() *int32 {
	return s.DbId
}

func (s *ListCategoryMountedTablesRequest) GetOffset() *int32 {
	return s.Offset
}

func (s *ListCategoryMountedTablesRequest) GetSize() *int32 {
	return s.Size
}

func (s *ListCategoryMountedTablesRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListCategoryMountedTablesRequest) SetCategoryId(v int64) *ListCategoryMountedTablesRequest {
	s.CategoryId = &v
	return s
}

func (s *ListCategoryMountedTablesRequest) SetDbId(v int32) *ListCategoryMountedTablesRequest {
	s.DbId = &v
	return s
}

func (s *ListCategoryMountedTablesRequest) SetOffset(v int32) *ListCategoryMountedTablesRequest {
	s.Offset = &v
	return s
}

func (s *ListCategoryMountedTablesRequest) SetSize(v int32) *ListCategoryMountedTablesRequest {
	s.Size = &v
	return s
}

func (s *ListCategoryMountedTablesRequest) SetTid(v int64) *ListCategoryMountedTablesRequest {
	s.Tid = &v
	return s
}

func (s *ListCategoryMountedTablesRequest) Validate() error {
	return dara.Validate(s)
}
