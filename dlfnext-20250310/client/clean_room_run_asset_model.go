// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomRunAsset interface {
	dara.Model
	String() string
	GoString() string
	SetAssetVersion(v int32) *CleanRoomRunAsset
	GetAssetVersion() *int32
	SetRef(v string) *CleanRoomRunAsset
	GetRef() *string
	SetSnapshotId(v int64) *CleanRoomRunAsset
	GetSnapshotId() *int64
}

type CleanRoomRunAsset struct {
	// 运行启动时冻结的资产可见范围版本号。
	//
	// example:
	//
	// 1
	AssetVersion *int32 `json:"assetVersion,omitempty" xml:"assetVersion,omitempty"`
	// 资产引用名称，格式为 <参与方别名>.<资产别名>。
	//
	// example:
	//
	// partner_a.users
	Ref *string `json:"ref,omitempty" xml:"ref,omitempty"`
	// 运行启动时冻结的源托管 Paimon 表快照 ID，确保整次运行读取一致的数据视图。
	//
	// example:
	//
	// 42
	SnapshotId *int64 `json:"snapshotId,omitempty" xml:"snapshotId,omitempty"`
}

func (s CleanRoomRunAsset) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomRunAsset) GoString() string {
	return s.String()
}

func (s *CleanRoomRunAsset) GetAssetVersion() *int32 {
	return s.AssetVersion
}

func (s *CleanRoomRunAsset) GetRef() *string {
	return s.Ref
}

func (s *CleanRoomRunAsset) GetSnapshotId() *int64 {
	return s.SnapshotId
}

func (s *CleanRoomRunAsset) SetAssetVersion(v int32) *CleanRoomRunAsset {
	s.AssetVersion = &v
	return s
}

func (s *CleanRoomRunAsset) SetRef(v string) *CleanRoomRunAsset {
	s.Ref = &v
	return s
}

func (s *CleanRoomRunAsset) SetSnapshotId(v int64) *CleanRoomRunAsset {
	s.SnapshotId = &v
	return s
}

func (s *CleanRoomRunAsset) Validate() error {
	return dara.Validate(s)
}
