// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMountTableToCategoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v int64) *MountTableToCategoryRequest
	GetCategoryId() *int64
	SetCategoryPath(v string) *MountTableToCategoryRequest
	GetCategoryPath() *string
	SetCreateMissingCategory(v bool) *MountTableToCategoryRequest
	GetCreateMissingCategory() *bool
	SetDbId(v string) *MountTableToCategoryRequest
	GetDbId() *string
	SetParentCategoryId(v int64) *MountTableToCategoryRequest
	GetParentCategoryId() *int64
	SetTableName(v string) *MountTableToCategoryRequest
	GetTableName() *string
	SetTid(v int64) *MountTableToCategoryRequest
	GetTid() *int64
}

type MountTableToCategoryRequest struct {
	// The ID of the target leaf category. This parameter and CategoryPath are mutually exclusive, and CategoryId takes precedence. You can call the ListAssetCategories operation to query the ID. If neither CategoryId nor CategoryPath is specified, the table is only unmounted from its existing categories.
	//
	// example:
	//
	// 123
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The path of the target category. Separate levels with forward slashes (/). The system locates existing categories level by level, up to four levels deep. The final category must be a leaf category.
	//
	// example:
	//
	// Business domain/Transaction/Order
	CategoryPath *string `json:"CategoryPath,omitempty" xml:"CategoryPath,omitempty"`
	// Specifies whether to create the categories in the CategoryPath level by level if they do not exist. Default value: false. If this parameter is set to false and the categories do not exist, a 404 error is returned to prevent accidental creation of categories due to incorrect paths.
	//
	// example:
	//
	// false
	CreateMissingCategory *bool `json:"CreateMissingCategory,omitempty" xml:"CreateMissingCategory,omitempty"`
	// The database ID. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain the database ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1***
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The ID of the starting parent category for CategoryPath. If you leave this parameter empty, the search starts from the root category.
	//
	// example:
	//
	// 100
	ParentCategoryId *int64 `json:"ParentCategoryId,omitempty" xml:"ParentCategoryId,omitempty"`
	// The table name.
	//
	// This parameter is required.
	//
	// example:
	//
	// order_info
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The tenant ID. You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s MountTableToCategoryRequest) String() string {
	return dara.Prettify(s)
}

func (s MountTableToCategoryRequest) GoString() string {
	return s.String()
}

func (s *MountTableToCategoryRequest) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *MountTableToCategoryRequest) GetCategoryPath() *string {
	return s.CategoryPath
}

func (s *MountTableToCategoryRequest) GetCreateMissingCategory() *bool {
	return s.CreateMissingCategory
}

func (s *MountTableToCategoryRequest) GetDbId() *string {
	return s.DbId
}

func (s *MountTableToCategoryRequest) GetParentCategoryId() *int64 {
	return s.ParentCategoryId
}

func (s *MountTableToCategoryRequest) GetTableName() *string {
	return s.TableName
}

func (s *MountTableToCategoryRequest) GetTid() *int64 {
	return s.Tid
}

func (s *MountTableToCategoryRequest) SetCategoryId(v int64) *MountTableToCategoryRequest {
	s.CategoryId = &v
	return s
}

func (s *MountTableToCategoryRequest) SetCategoryPath(v string) *MountTableToCategoryRequest {
	s.CategoryPath = &v
	return s
}

func (s *MountTableToCategoryRequest) SetCreateMissingCategory(v bool) *MountTableToCategoryRequest {
	s.CreateMissingCategory = &v
	return s
}

func (s *MountTableToCategoryRequest) SetDbId(v string) *MountTableToCategoryRequest {
	s.DbId = &v
	return s
}

func (s *MountTableToCategoryRequest) SetParentCategoryId(v int64) *MountTableToCategoryRequest {
	s.ParentCategoryId = &v
	return s
}

func (s *MountTableToCategoryRequest) SetTableName(v string) *MountTableToCategoryRequest {
	s.TableName = &v
	return s
}

func (s *MountTableToCategoryRequest) SetTid(v int64) *MountTableToCategoryRequest {
	s.Tid = &v
	return s
}

func (s *MountTableToCategoryRequest) Validate() error {
	return dara.Validate(s)
}
