// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetCategoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetParentCategoryId(v int64) *ListAssetCategoriesRequest
	GetParentCategoryId() *int64
	SetTid(v int64) *ListAssetCategoriesRequest
	GetTid() *int64
}

type ListAssetCategoriesRequest struct {
	// The parent folder ID to start from. Leave this parameter empty to start from the root folder.
	//
	// example:
	//
	// 100
	ParentCategoryId *int64 `json:"ParentCategoryId,omitempty" xml:"ParentCategoryId,omitempty"`
	// The tenant ID.
	//
	// > You can view the tenant ID by hovering over the profile icon in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListAssetCategoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetCategoriesRequest) GoString() string {
	return s.String()
}

func (s *ListAssetCategoriesRequest) GetParentCategoryId() *int64 {
	return s.ParentCategoryId
}

func (s *ListAssetCategoriesRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListAssetCategoriesRequest) SetParentCategoryId(v int64) *ListAssetCategoriesRequest {
	s.ParentCategoryId = &v
	return s
}

func (s *ListAssetCategoriesRequest) SetTid(v int64) *ListAssetCategoriesRequest {
	s.Tid = &v
	return s
}

func (s *ListAssetCategoriesRequest) Validate() error {
	return dara.Validate(s)
}
