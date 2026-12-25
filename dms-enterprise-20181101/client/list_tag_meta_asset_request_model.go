// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTagMetaAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMetaParentId(v string) *ListTagMetaAssetRequest
	GetMetaParentId() *string
	SetMetaType(v string) *ListTagMetaAssetRequest
	GetMetaType() *string
	SetPageNumber(v int32) *ListTagMetaAssetRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTagMetaAssetRequest
	GetPageSize() *int32
	SetSearchKey(v string) *ListTagMetaAssetRequest
	GetSearchKey() *string
	SetTagName(v string) *ListTagMetaAssetRequest
	GetTagName() *string
	SetTid(v int64) *ListTagMetaAssetRequest
	GetTid() *int64
}

type ListTagMetaAssetRequest struct {
	// The parent MetaId of the asset.
	//
	// - To retrieve the database list on the left side of the DataAgent data center, you do not need to specify this parameter.
	//
	// - To retrieve the table list of a specific database, set this parameter to the corresponding dbId.
	//
	// example:
	//
	// 123456
	MetaParentId *string `json:"MetaParentId,omitempty" xml:"MetaParentId,omitempty"`
	// The metadata type.
	//
	// - To retrieve the database list, set this parameter to META_DATABASE.
	//
	// - To retrieve the table list of a specific database, set this parameter to META_TABLE.
	//
	// This parameter is required.
	//
	// example:
	//
	// META_DATABASE
	MetaType *string `json:"MetaType,omitempty" xml:"MetaType,omitempty"`
	// The page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search keyword. Fuzzy search is supported.
	//
	// example:
	//
	// test
	SearchKey *string `json:"SearchKey,omitempty" xml:"SearchKey,omitempty"`
	// The tag name. To retrieve the database and table information in a DataAgent workspace, pass the value in the following format: `sys::DMS-DA::${DataAgentRegionId}::space:${DataAgentWorkspaceId}`.
	//
	// This parameter is required.
	//
	// example:
	//
	// sys::DMS-DA::cn-hangzhou::space:abcde
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// The tenant ID.
	//
	// > You can obtain the tenant ID by hovering over the profile picture in the upper-right corner of the system. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListTagMetaAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTagMetaAssetRequest) GoString() string {
	return s.String()
}

func (s *ListTagMetaAssetRequest) GetMetaParentId() *string {
	return s.MetaParentId
}

func (s *ListTagMetaAssetRequest) GetMetaType() *string {
	return s.MetaType
}

func (s *ListTagMetaAssetRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTagMetaAssetRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTagMetaAssetRequest) GetSearchKey() *string {
	return s.SearchKey
}

func (s *ListTagMetaAssetRequest) GetTagName() *string {
	return s.TagName
}

func (s *ListTagMetaAssetRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListTagMetaAssetRequest) SetMetaParentId(v string) *ListTagMetaAssetRequest {
	s.MetaParentId = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetMetaType(v string) *ListTagMetaAssetRequest {
	s.MetaType = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetPageNumber(v int32) *ListTagMetaAssetRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetPageSize(v int32) *ListTagMetaAssetRequest {
	s.PageSize = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetSearchKey(v string) *ListTagMetaAssetRequest {
	s.SearchKey = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetTagName(v string) *ListTagMetaAssetRequest {
	s.TagName = &v
	return s
}

func (s *ListTagMetaAssetRequest) SetTid(v int64) *ListTagMetaAssetRequest {
	s.Tid = &v
	return s
}

func (s *ListTagMetaAssetRequest) Validate() error {
	return dara.Validate(s)
}
