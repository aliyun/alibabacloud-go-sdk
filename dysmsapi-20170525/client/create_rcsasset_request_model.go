// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRCSAssetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetFileOssKey(v string) *CreateRCSAssetRequest
	GetAssetFileOssKey() *string
	SetAssetFileType(v int64) *CreateRCSAssetRequest
	GetAssetFileType() *int64
	SetSignName(v string) *CreateRCSAssetRequest
	GetSignName() *string
	SetThumbnailFileOssKey(v string) *CreateRCSAssetRequest
	GetThumbnailFileOssKey() *string
}

type CreateRCSAssetRequest struct {
	// The OSS key of the asset file. After you obtain the OSS configurations by calling the GetOSSInfoForUploadFile operation and upload the file directly to OSS, pass the returned ossKey value. This parameter is required and can be up to 512 characters in length.
	//
	// For more information about how to upload a file to OSS and obtain the AssetFileOssKey, see [Upload files to OSS](https://www.alibabacloud.com/help/en/sms/upload-files-through-oss).
	//
	// This parameter is required.
	//
	// example:
	//
	// media/image_20260101.jpg
	AssetFileOssKey *string `json:"AssetFileOssKey,omitempty" xml:"AssetFileOssKey,omitempty"`
	// The type of the asset file. This parameter is required. Valid values:
	//
	// - **1**: Image. Supported formats include JPG, JPEG, PNG, BMP, and GIF. The maximum size is 20 MB.
	//
	// - **2**: Audio. Supported formats include AMR, MP3, M4A, and AAC. The maximum size is 20 MB.
	//
	// - **3**: Video. Supported formats include 3GP, MP4, and WEBM. The maximum size is 20 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	AssetFileType *int64 `json:"AssetFileType,omitempty" xml:"AssetFileType,omitempty"`
	// The signature name. This parameter is required and can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The OSS key of the thumbnail file. This parameter is optional for images, but required for audio and video files. Supported formats include JPG, JPEG, PNG, and BMP. The maximum size is 64 KB. The value can be up to 512 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// media/thumb_20260101.jpg
	ThumbnailFileOssKey *string `json:"ThumbnailFileOssKey,omitempty" xml:"ThumbnailFileOssKey,omitempty"`
}

func (s CreateRCSAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRCSAssetRequest) GoString() string {
	return s.String()
}

func (s *CreateRCSAssetRequest) GetAssetFileOssKey() *string {
	return s.AssetFileOssKey
}

func (s *CreateRCSAssetRequest) GetAssetFileType() *int64 {
	return s.AssetFileType
}

func (s *CreateRCSAssetRequest) GetSignName() *string {
	return s.SignName
}

func (s *CreateRCSAssetRequest) GetThumbnailFileOssKey() *string {
	return s.ThumbnailFileOssKey
}

func (s *CreateRCSAssetRequest) SetAssetFileOssKey(v string) *CreateRCSAssetRequest {
	s.AssetFileOssKey = &v
	return s
}

func (s *CreateRCSAssetRequest) SetAssetFileType(v int64) *CreateRCSAssetRequest {
	s.AssetFileType = &v
	return s
}

func (s *CreateRCSAssetRequest) SetSignName(v string) *CreateRCSAssetRequest {
	s.SignName = &v
	return s
}

func (s *CreateRCSAssetRequest) SetThumbnailFileOssKey(v string) *CreateRCSAssetRequest {
	s.ThumbnailFileOssKey = &v
	return s
}

func (s *CreateRCSAssetRequest) Validate() error {
	return dara.Validate(s)
}
