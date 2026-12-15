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
	// The asset version frozen at runtime.
	//
	// example:
	//
	// 2
	AssetVersion *int32 `json:"assetVersion,omitempty" xml:"assetVersion,omitempty"`
	// The asset referenced at runtime, in the format of <participant alias>.<asset alias>.
	//
	// example:
	//
	// owner.trips
	Ref *string `json:"ref,omitempty" xml:"ref,omitempty"`
	// The Paimon snapshot ID frozen at runtime.
	//
	// example:
	//
	// 1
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
