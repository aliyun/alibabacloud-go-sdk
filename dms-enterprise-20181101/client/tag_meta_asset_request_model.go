// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTagMetaAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTagIfNotExists(v bool) *TagMetaAssetRequest
	GetCreateTagIfNotExists() *bool
	SetMetaItems(v []*TagMetaAssetRequestMetaItems) *TagMetaAssetRequest
	GetMetaItems() []*TagMetaAssetRequestMetaItems
	SetMetaType(v string) *TagMetaAssetRequest
	GetMetaType() *string
	SetTagName(v string) *TagMetaAssetRequest
	GetTagName() *string
	SetTagSpread(v bool) *TagMetaAssetRequest
	GetTagSpread() *bool
	SetTid(v int64) *TagMetaAssetRequest
	GetTid() *int64
}

type TagMetaAssetRequest struct {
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
	MetaItems []*TagMetaAssetRequestMetaItems `json:"MetaItems,omitempty" xml:"MetaItems,omitempty" type:"Repeated"`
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

func (s TagMetaAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s TagMetaAssetRequest) GoString() string {
	return s.String()
}

func (s *TagMetaAssetRequest) GetCreateTagIfNotExists() *bool {
	return s.CreateTagIfNotExists
}

func (s *TagMetaAssetRequest) GetMetaItems() []*TagMetaAssetRequestMetaItems {
	return s.MetaItems
}

func (s *TagMetaAssetRequest) GetMetaType() *string {
	return s.MetaType
}

func (s *TagMetaAssetRequest) GetTagName() *string {
	return s.TagName
}

func (s *TagMetaAssetRequest) GetTagSpread() *bool {
	return s.TagSpread
}

func (s *TagMetaAssetRequest) GetTid() *int64 {
	return s.Tid
}

func (s *TagMetaAssetRequest) SetCreateTagIfNotExists(v bool) *TagMetaAssetRequest {
	s.CreateTagIfNotExists = &v
	return s
}

func (s *TagMetaAssetRequest) SetMetaItems(v []*TagMetaAssetRequestMetaItems) *TagMetaAssetRequest {
	s.MetaItems = v
	return s
}

func (s *TagMetaAssetRequest) SetMetaType(v string) *TagMetaAssetRequest {
	s.MetaType = &v
	return s
}

func (s *TagMetaAssetRequest) SetTagName(v string) *TagMetaAssetRequest {
	s.TagName = &v
	return s
}

func (s *TagMetaAssetRequest) SetTagSpread(v bool) *TagMetaAssetRequest {
	s.TagSpread = &v
	return s
}

func (s *TagMetaAssetRequest) SetTid(v int64) *TagMetaAssetRequest {
	s.Tid = &v
	return s
}

func (s *TagMetaAssetRequest) Validate() error {
	if s.MetaItems != nil {
		for _, item := range s.MetaItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TagMetaAssetRequestMetaItems struct {
	// The identifier of the table asset. When MetaType is set to META_TABLE, the format is `dbId,tableFullName`, where dbId is the DMS database ID and tableFullName is the table name. For SQL Server tables, use `schema name.table name` as the tableFullName.
	//
	// This parameter is required.
	//
	// example:
	//
	// 67040567,slice_snapshot_intervals_2025_11_03
	MetaId *string `json:"MetaId,omitempty" xml:"MetaId,omitempty"`
}

func (s TagMetaAssetRequestMetaItems) String() string {
	return dara.Prettify(s)
}

func (s TagMetaAssetRequestMetaItems) GoString() string {
	return s.String()
}

func (s *TagMetaAssetRequestMetaItems) GetMetaId() *string {
	return s.MetaId
}

func (s *TagMetaAssetRequestMetaItems) SetMetaId(v string) *TagMetaAssetRequestMetaItems {
	s.MetaId = &v
	return s
}

func (s *TagMetaAssetRequestMetaItems) Validate() error {
	return dara.Validate(s)
}
