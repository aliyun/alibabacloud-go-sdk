// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWatermarkSignTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowOverwrite(v bool) *CreateWatermarkSignTaskRequest
	GetAllowOverwrite() *bool
	SetClientToken(v string) *CreateWatermarkSignTaskRequest
	GetClientToken() *string
	SetCustomAssertions(v string) *CreateWatermarkSignTaskRequest
	GetCustomAssertions() *string
	SetFileType(v string) *CreateWatermarkSignTaskRequest
	GetFileType() *string
	SetFileUrl(v string) *CreateWatermarkSignTaskRequest
	GetFileUrl() *string
	SetLevel(v string) *CreateWatermarkSignTaskRequest
	GetLevel() *string
	SetReserved(v string) *CreateWatermarkSignTaskRequest
	GetReserved() *string
	SetSoftwareAgent(v string) *CreateWatermarkSignTaskRequest
	GetSoftwareAgent() *string
	SetSourceType(v string) *CreateWatermarkSignTaskRequest
	GetSourceType() *string
	SetTargetBucketName(v string) *CreateWatermarkSignTaskRequest
	GetTargetBucketName() *string
	SetTargetBucketRegion(v string) *CreateWatermarkSignTaskRequest
	GetTargetBucketRegion() *string
	SetTargetObjectKey(v string) *CreateWatermarkSignTaskRequest
	GetTargetObjectKey() *string
	SetWatermarkContent(v string) *CreateWatermarkSignTaskRequest
	GetWatermarkContent() *string
}

type CreateWatermarkSignTaskRequest struct {
	// Specifies whether to allow overwriting when the target object already exists. Default value: false. If the default value is used and the target object exists, the creation is rejected. If you set this parameter to true, existing objects can be overwritten, which supports in-place signing where the target object key can be the same as the source object key.
	//
	// example:
	//
	// false
	AllowOverwrite *bool `json:"AllowOverwrite,omitempty" xml:"AllowOverwrite,omitempty"`
	// The idempotency parameter.
	//
	// example:
	//
	// xxx
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The optional custom C2PA assertions. The value is a JSON array string. You can specify up to 64 assertions, and each assertion cannot exceed 4,096 bytes.
	//
	// example:
	//
	// [{"label":"com.xxx.internal","data":{"meta_id":"emp001","generation":{"modelVersion":"2.1","count":3},"tags":["AI-generated","E-commerce"],"enabled":true,"optional":null}}]
	CustomAssertions *string `json:"CustomAssertions,omitempty" xml:"CustomAssertions,omitempty"`
	// The file type. Valid values: image, video, and audio. For audio files, watermarks are always processed through the EAS pipeline, the capacity is always 32 bits (auto_len is invalid), and the file name extension of the signed output is always .wav.
	//
	// This parameter is required.
	//
	// example:
	//
	// video
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The URL of the file to be processed. You must specify either this parameter or ObjectKey. Images, videos, and audio files are supported. Only HTTP and HTTPS protocols are supported. The source file name extension is verified based on the intersection of the C2PA signing capabilities and the watermark level capabilities. For images, only .jpg, .jpeg, and .png are supported. For videos, only .mp4 is supported, and the video duration cannot exceed 10 minutes and the file size cannot exceed 100 MB. For audio files, only .flac, .m4a, .mp3, and .wav are supported.
	//
	// example:
	//
	// https://example.com/images/photo.png?token=xxx
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The watermark embedding strength. Valid values: 0 to 3. Default value: 2. A higher strength indicates better robustness but lower visual quality.
	//
	// This parameter is required.
	//
	// example:
	//
	// "2"
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The reserved parameter. It is used to pass extended parameters such as subkeys. Example: subkey:xxx. A subkey is used to isolate different customers under the same primary key and cannot contain commas.
	//
	// example:
	//
	// ""
	Reserved *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The optional name of the software that generated the content. It is used for C2PA tracing. The current version does not support writing to the DigiCert manifest.
	//
	// example:
	//
	// Adobe Photoshop 25.0
	SoftwareAgent *string `json:"SoftwareAgent,omitempty" xml:"SoftwareAgent,omitempty"`
	// The optional content source type. It is used for C2PA tracing. The current version does not support writing to the DigiCert manifest.
	//
	// example:
	//
	// digitalCapture
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The optional name of the user\"s OSS bucket to which the signing result is written. If this parameter is left empty, the result is written to an internal bucket of the service and returned through SignedFileUrl.
	//
	// example:
	//
	// test-bucket
	TargetBucketName *string `json:"TargetBucketName,omitempty" xml:"TargetBucketName,omitempty"`
	// The region ID of the user\"s OSS bucket. This parameter is required when TargetBucketName is not empty. Example: cn-hangzhou.
	//
	// example:
	//
	// cn-hangzhou
	TargetBucketRegion *string `json:"TargetBucketRegion,omitempty" xml:"TargetBucketRegion,omitempty"`
	// The optional full object key of the signed output written to the user\"s bucket. This parameter must be provided together with TargetBucketName. The value must start with ai-deepsign-signed/ and must be a full object name including the file name extension, not a directory prefix. The server does not append the _signed suffix or a trailing slash.
	//
	// example:
	//
	// ai-deepsign-signed/2026/photo.png
	TargetObjectKey *string `json:"TargetObjectKey,omitempty" xml:"TargetObjectKey,omitempty"`
	// The watermark content. The service internally maps the content to an integer watermark ID and restores the original content when the watermark is extracted.
	//
	// This parameter is required.
	//
	// example:
	//
	// wm-e2e-85970647
	WatermarkContent *string `json:"WatermarkContent,omitempty" xml:"WatermarkContent,omitempty"`
}

func (s CreateWatermarkSignTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWatermarkSignTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateWatermarkSignTaskRequest) GetAllowOverwrite() *bool {
	return s.AllowOverwrite
}

func (s *CreateWatermarkSignTaskRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWatermarkSignTaskRequest) GetCustomAssertions() *string {
	return s.CustomAssertions
}

func (s *CreateWatermarkSignTaskRequest) GetFileType() *string {
	return s.FileType
}

func (s *CreateWatermarkSignTaskRequest) GetFileUrl() *string {
	return s.FileUrl
}

func (s *CreateWatermarkSignTaskRequest) GetLevel() *string {
	return s.Level
}

func (s *CreateWatermarkSignTaskRequest) GetReserved() *string {
	return s.Reserved
}

func (s *CreateWatermarkSignTaskRequest) GetSoftwareAgent() *string {
	return s.SoftwareAgent
}

func (s *CreateWatermarkSignTaskRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateWatermarkSignTaskRequest) GetTargetBucketName() *string {
	return s.TargetBucketName
}

func (s *CreateWatermarkSignTaskRequest) GetTargetBucketRegion() *string {
	return s.TargetBucketRegion
}

func (s *CreateWatermarkSignTaskRequest) GetTargetObjectKey() *string {
	return s.TargetObjectKey
}

func (s *CreateWatermarkSignTaskRequest) GetWatermarkContent() *string {
	return s.WatermarkContent
}

func (s *CreateWatermarkSignTaskRequest) SetAllowOverwrite(v bool) *CreateWatermarkSignTaskRequest {
	s.AllowOverwrite = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetClientToken(v string) *CreateWatermarkSignTaskRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetCustomAssertions(v string) *CreateWatermarkSignTaskRequest {
	s.CustomAssertions = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetFileType(v string) *CreateWatermarkSignTaskRequest {
	s.FileType = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetFileUrl(v string) *CreateWatermarkSignTaskRequest {
	s.FileUrl = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetLevel(v string) *CreateWatermarkSignTaskRequest {
	s.Level = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetReserved(v string) *CreateWatermarkSignTaskRequest {
	s.Reserved = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetSoftwareAgent(v string) *CreateWatermarkSignTaskRequest {
	s.SoftwareAgent = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetSourceType(v string) *CreateWatermarkSignTaskRequest {
	s.SourceType = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetTargetBucketName(v string) *CreateWatermarkSignTaskRequest {
	s.TargetBucketName = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetTargetBucketRegion(v string) *CreateWatermarkSignTaskRequest {
	s.TargetBucketRegion = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetTargetObjectKey(v string) *CreateWatermarkSignTaskRequest {
	s.TargetObjectKey = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) SetWatermarkContent(v string) *CreateWatermarkSignTaskRequest {
	s.WatermarkContent = &v
	return s
}

func (s *CreateWatermarkSignTaskRequest) Validate() error {
	return dara.Validate(s)
}
