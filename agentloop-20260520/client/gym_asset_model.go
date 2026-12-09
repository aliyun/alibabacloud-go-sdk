// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGymAsset interface {
	dara.Model
	String() string
	GoString() string
	SetAssetId(v string) *GymAsset
	GetAssetId() *string
	SetAvailable(v bool) *GymAsset
	GetAvailable() *bool
	SetByteSize(v int64) *GymAsset
	GetByteSize() *int64
	SetCanPreview(v bool) *GymAsset
	GetCanPreview() *bool
	SetContent(v string) *GymAsset
	GetContent() *string
	SetDigest(v string) *GymAsset
	GetDigest() *string
	SetName(v string) *GymAsset
	GetName() *string
	SetReason(v string) *GymAsset
	GetReason() *string
	SetRelativePath(v string) *GymAsset
	GetRelativePath() *string
	SetSelectable(v bool) *GymAsset
	GetSelectable() *bool
	SetTargetId(v string) *GymAsset
	GetTargetId() *string
	SetVersion(v string) *GymAsset
	GetVersion() *string
}

type GymAsset struct {
	// The asset ID in the snapshot.
	//
	// example:
	//
	// prompt-system
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// Indicates whether the asset is available.
	//
	// example:
	//
	// true
	Available *bool `json:"available,omitempty" xml:"available,omitempty"`
	// The size of the asset, in bytes.
	//
	// example:
	//
	// 1024
	ByteSize *int64 `json:"byteSize,omitempty" xml:"byteSize,omitempty"`
	// Indicates whether the asset content can be previewed in the current response.
	//
	// example:
	//
	// true
	CanPreview *bool `json:"canPreview,omitempty" xml:"canPreview,omitempty"`
	// The snapshot content, which is omitted when preview is unavailable or the return budget is exceeded.
	//
	// example:
	//
	// Please answer the user\"s question
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The SHA-256 digest of the asset content.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Digest *string `json:"digest,omitempty" xml:"digest,omitempty"`
	// The asset name.
	//
	// example:
	//
	// system.md
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The reason why the asset cannot be selected.
	//
	// example:
	//
	// The file is too large
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The relative path of the asset in the snapshot.
	//
	// example:
	//
	// prompts/system.md
	RelativePath *string `json:"relativePath,omitempty" xml:"relativePath,omitempty"`
	// Indicates whether the asset can be selected as an optimization target.
	//
	// example:
	//
	// true
	Selectable *bool `json:"selectable,omitempty" xml:"selectable,omitempty"`
	// The optimization target identifier, preferring the asset relative path.
	//
	// example:
	//
	// prompts/system.md
	TargetId *string `json:"targetId,omitempty" xml:"targetId,omitempty"`
	// The skill version, applicable only to skill assets.
	//
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GymAsset) String() string {
	return dara.Prettify(s)
}

func (s GymAsset) GoString() string {
	return s.String()
}

func (s *GymAsset) GetAssetId() *string {
	return s.AssetId
}

func (s *GymAsset) GetAvailable() *bool {
	return s.Available
}

func (s *GymAsset) GetByteSize() *int64 {
	return s.ByteSize
}

func (s *GymAsset) GetCanPreview() *bool {
	return s.CanPreview
}

func (s *GymAsset) GetContent() *string {
	return s.Content
}

func (s *GymAsset) GetDigest() *string {
	return s.Digest
}

func (s *GymAsset) GetName() *string {
	return s.Name
}

func (s *GymAsset) GetReason() *string {
	return s.Reason
}

func (s *GymAsset) GetRelativePath() *string {
	return s.RelativePath
}

func (s *GymAsset) GetSelectable() *bool {
	return s.Selectable
}

func (s *GymAsset) GetTargetId() *string {
	return s.TargetId
}

func (s *GymAsset) GetVersion() *string {
	return s.Version
}

func (s *GymAsset) SetAssetId(v string) *GymAsset {
	s.AssetId = &v
	return s
}

func (s *GymAsset) SetAvailable(v bool) *GymAsset {
	s.Available = &v
	return s
}

func (s *GymAsset) SetByteSize(v int64) *GymAsset {
	s.ByteSize = &v
	return s
}

func (s *GymAsset) SetCanPreview(v bool) *GymAsset {
	s.CanPreview = &v
	return s
}

func (s *GymAsset) SetContent(v string) *GymAsset {
	s.Content = &v
	return s
}

func (s *GymAsset) SetDigest(v string) *GymAsset {
	s.Digest = &v
	return s
}

func (s *GymAsset) SetName(v string) *GymAsset {
	s.Name = &v
	return s
}

func (s *GymAsset) SetReason(v string) *GymAsset {
	s.Reason = &v
	return s
}

func (s *GymAsset) SetRelativePath(v string) *GymAsset {
	s.RelativePath = &v
	return s
}

func (s *GymAsset) SetSelectable(v bool) *GymAsset {
	s.Selectable = &v
	return s
}

func (s *GymAsset) SetTargetId(v string) *GymAsset {
	s.TargetId = &v
	return s
}

func (s *GymAsset) SetVersion(v string) *GymAsset {
	s.Version = &v
	return s
}

func (s *GymAsset) Validate() error {
	return dara.Validate(s)
}
