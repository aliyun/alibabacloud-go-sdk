// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVodPackagingAsset interface {
	dara.Model
	String() string
	GoString() string
	SetAssetName(v string) *VodPackagingAsset
	GetAssetName() *string
	SetContentId(v string) *VodPackagingAsset
	GetContentId() *string
	SetCreateTime(v string) *VodPackagingAsset
	GetCreateTime() *string
	SetGroupName(v string) *VodPackagingAsset
	GetGroupName() *string
	SetInput(v *VodPackagingAssetInput) *VodPackagingAsset
	GetInput() *VodPackagingAssetInput
}

type VodPackagingAsset struct {
	// The asset name. It must be unique per user, have a maximum length of 128 characters, and match the format [A-Za-z0-9_-]+.
	//
	// example:
	//
	// example-asset
	AssetName *string `json:"AssetName,omitempty" xml:"AssetName,omitempty"`
	// The content ID in the digital rights management (DRM) system. The format is [A-Za-z0-9_-]+, and the maximum length is 256 characters.
	//
	// example:
	//
	// example-content
	ContentId *string `json:"ContentId,omitempty" xml:"ContentId,omitempty"`
	// The creation time. The format is 2024-11-21T06:45:32Z, which indicates 2024-11-21 14:45:32 in UTC+8.
	//
	// example:
	//
	// 2024-11-21T06:45:32Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The name of the packaging group to which the VOD packaging asset belongs, which is used to associate the packaging configurations and playback domain names of the group.
	//
	// example:
	//
	// example-group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The asset input configuration.
	Input *VodPackagingAssetInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
}

func (s VodPackagingAsset) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingAsset) GoString() string {
	return s.String()
}

func (s *VodPackagingAsset) GetAssetName() *string {
	return s.AssetName
}

func (s *VodPackagingAsset) GetContentId() *string {
	return s.ContentId
}

func (s *VodPackagingAsset) GetCreateTime() *string {
	return s.CreateTime
}

func (s *VodPackagingAsset) GetGroupName() *string {
	return s.GroupName
}

func (s *VodPackagingAsset) GetInput() *VodPackagingAssetInput {
	return s.Input
}

func (s *VodPackagingAsset) SetAssetName(v string) *VodPackagingAsset {
	s.AssetName = &v
	return s
}

func (s *VodPackagingAsset) SetContentId(v string) *VodPackagingAsset {
	s.ContentId = &v
	return s
}

func (s *VodPackagingAsset) SetCreateTime(v string) *VodPackagingAsset {
	s.CreateTime = &v
	return s
}

func (s *VodPackagingAsset) SetGroupName(v string) *VodPackagingAsset {
	s.GroupName = &v
	return s
}

func (s *VodPackagingAsset) SetInput(v *VodPackagingAssetInput) *VodPackagingAsset {
	s.Input = v
	return s
}

func (s *VodPackagingAsset) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VodPackagingAssetInput struct {
	// The input media asset. Currently, only OSS paths are supported, such as OSS://test-bucket/video/202208/test.m3u8. Only inputs with the .m3u8 extension are supported.
	//
	// example:
	//
	// OSS://test-bucket/video/202208/test.m3u8
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The input type. Currently, only Object Storage Service (OSS) is supported.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s VodPackagingAssetInput) String() string {
	return dara.Prettify(s)
}

func (s VodPackagingAssetInput) GoString() string {
	return s.String()
}

func (s *VodPackagingAssetInput) GetMedia() *string {
	return s.Media
}

func (s *VodPackagingAssetInput) GetType() *string {
	return s.Type
}

func (s *VodPackagingAssetInput) SetMedia(v string) *VodPackagingAssetInput {
	s.Media = &v
	return s
}

func (s *VodPackagingAssetInput) SetType(v string) *VodPackagingAssetInput {
	s.Type = &v
	return s
}

func (s *VodPackagingAssetInput) Validate() error {
	return dara.Validate(s)
}
