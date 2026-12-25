// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTagMetaAssetShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTagIfNotExists(v bool) *TagMetaAssetShrinkRequest
	GetCreateTagIfNotExists() *bool
	SetMetaItemsShrink(v string) *TagMetaAssetShrinkRequest
	GetMetaItemsShrink() *string
	SetMetaType(v string) *TagMetaAssetShrinkRequest
	GetMetaType() *string
	SetTagName(v string) *TagMetaAssetShrinkRequest
	GetTagName() *string
	SetTagSpread(v bool) *TagMetaAssetShrinkRequest
	GetTagSpread() *bool
	SetTid(v int64) *TagMetaAssetShrinkRequest
	GetTid() *int64
}

type TagMetaAssetShrinkRequest struct {
	// Specifies whether to enable automatic creation of the label if it does not exist. Valid values:
	//
	// - true: Enables automatic creation of the label.
	//
	// - false: Does not enable automatic creation of the label.
	//
	// Set the value to true in DataAgent scenarios.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	CreateTagIfNotExists *bool `json:"CreateTagIfNotExists,omitempty" xml:"CreateTagIfNotExists,omitempty"`
	// The list of table assets to which the tag is bound. Specify the list in JSON array format. Each element specifies a table by using MetaId.
	//
	// This parameter is required.
	MetaItemsShrink *string `json:"MetaItems,omitempty" xml:"MetaItems,omitempty"`
	// The Asset Type to which the label is attached. Set the value to META_TABLE, which indicates a table asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// META_TABLE
	MetaType *string `json:"MetaType,omitempty" xml:"MetaType,omitempty"`
	// The tag name. In DataAgent workspace scenarios, use the following format: `sys::DMS-DA::${DataAgentRegionId}::space:${DataAgentWorkspaceId}`. DataAgentRegionId is the region ID of DataAgent, and DataAgentWorkspaceId is the workspace ID. Use the same TagName when adding and querying the database and table information of the same workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// sys::DMS-DA::cn-hangzhou::space:2vv52gg2ooqqea518c2mp4dbq
	TagName *string `json:"TagName,omitempty" xml:"TagName,omitempty"`
	// Specifies whether to propagate the tag. Valid values:
	//
	// - true: The tag of the table asset is propagated upward to the parent database.
	//
	// - false: The tag is not propagated.
	//
	// Set the value to true in DataAgent scenarios so that the parent database can be obtained by querying the database list through ListTagMetaAsset.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	TagSpread *bool `json:"TagSpread,omitempty" xml:"TagSpread,omitempty"`
	// The tenant ID.
	//
	// > You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s TagMetaAssetShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TagMetaAssetShrinkRequest) GoString() string {
	return s.String()
}

func (s *TagMetaAssetShrinkRequest) GetCreateTagIfNotExists() *bool {
	return s.CreateTagIfNotExists
}

func (s *TagMetaAssetShrinkRequest) GetMetaItemsShrink() *string {
	return s.MetaItemsShrink
}

func (s *TagMetaAssetShrinkRequest) GetMetaType() *string {
	return s.MetaType
}

func (s *TagMetaAssetShrinkRequest) GetTagName() *string {
	return s.TagName
}

func (s *TagMetaAssetShrinkRequest) GetTagSpread() *bool {
	return s.TagSpread
}

func (s *TagMetaAssetShrinkRequest) GetTid() *int64 {
	return s.Tid
}

func (s *TagMetaAssetShrinkRequest) SetCreateTagIfNotExists(v bool) *TagMetaAssetShrinkRequest {
	s.CreateTagIfNotExists = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) SetMetaItemsShrink(v string) *TagMetaAssetShrinkRequest {
	s.MetaItemsShrink = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) SetMetaType(v string) *TagMetaAssetShrinkRequest {
	s.MetaType = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) SetTagName(v string) *TagMetaAssetShrinkRequest {
	s.TagName = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) SetTagSpread(v bool) *TagMetaAssetShrinkRequest {
	s.TagSpread = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) SetTid(v int64) *TagMetaAssetShrinkRequest {
	s.Tid = &v
	return s
}

func (s *TagMetaAssetShrinkRequest) Validate() error {
	return dara.Validate(s)
}
