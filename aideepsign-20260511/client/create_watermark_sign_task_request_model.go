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
	SetIngredientFileUrl(v string) *CreateWatermarkSignTaskRequest
	GetIngredientFileUrl() *string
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
	// Optional. Specifies whether to allow overwriting when the target object already exists. Default value: false. If set to false, the creation is rejected when the target object exists. If set to true, existing objects can be overwritten, which supports in-place signing where the target object key can be the same as the source.
	//
	// example:
	//
	// false
	AllowOverwrite *bool `json:"AllowOverwrite,omitempty" xml:"AllowOverwrite,omitempty"`
	// The idempotency parameter.
	//
	// example:
	//
	// 12xxx33
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Optional. The custom C2PA assertions in the JSON array string format. You can specify up to 64 assertions, and each assertion cannot exceed 4,096 bytes.
	//
	// example:
	//
	// [{"label":"com.xxx.internal","data":{"meta_id":"emp001","generation":{"modelVersion":"2.1","count":3},"tags":["AI-generated","E-commerce"],"enabled":true,"optional":null}}]
	CustomAssertions *string `json:"CustomAssertions,omitempty" xml:"CustomAssertions,omitempty"`
	// The file type. Valid values:
	//
	// - image: Image.
	//
	// - video: Video.
	//
	// - audio: Audio.
	//
	// This parameter is required.
	//
	// example:
	//
	// video
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The URL of the file to be processed. The file can be an image, video, or audio file. Only HTTP and HTTPS protocols are supported. The source file extension is validated based on the intersection of C2PA signing capabilities and watermark level capabilities. For images, only .jpg, .jpeg, and .png are supported. For videos, only .mp4 is supported, with a duration of up to 10 minutes and a size of up to 100 MB. For audio, only .flac, .m4a, .mp3, and .wav are supported.
	//
	// example:
	//
	// https://example.com/images/photo.png?token=xxx
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// Optional. The complete HTTP or HTTPS URL of the external C2PA ingredient that the service can directly download. If this parameter is omitted, left empty, or if the ingredient download fails or exceeds the size limit, the signing process continues without the external ingredient.
	//
	// example:
	//
	// https://example.com/images/photo.png?token=xxx
	IngredientFileUrl *string `json:"IngredientFileUrl,omitempty" xml:"IngredientFileUrl,omitempty"`
	// The watermark embedding strength. Valid values: 0 to 3. Default value: 2. A higher strength indicates better robustness but lower visual quality.
	//
	// This parameter is required.
	//
	// example:
	//
	// "2"
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The extended parameters in the "key:value" string format. Supported keys:
	//
	// 	- embed_frame_step (integer ≥ 1): The frame sampling interval. A value of N indicates that a watermark is embedded in one out of every N frames. Default value: 1, which means watermarks are embedded in all frames.
	//
	// Precautions:
	//
	// 1. embed_frame_step is valid only for videos. If it is passed for non-video files, an InvalidParam error is returned.
	//
	// 2. Unknown keys are ignored. If the key-value format is invalid, an InvalidParam error is returned. This parameter is not required for extraction.
	//
	// example:
	//
	// "embed_frame_step:2"
	Reserved *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// Optional. The name of the software that generated the content, used for C2PA tracing.
	//
	// example:
	//
	// Adobe Photoshop 25.0
	SoftwareAgent *string `json:"SoftwareAgent,omitempty" xml:"SoftwareAgent,omitempty"`
	// Optional. The content source type for C2PA tracing. Maximum length: 128 characters. It supports 19 short names and their corresponding complete HTTP URIs, and is case-sensitive. Examples: digitalCapture and trainedAlgorithmicMedia. The source declaration is written into the content credentials of the signature file. If this parameter is not specified, no additional declaration is made. The service will deny invalid values during the creation phase. For the complete enumeration and URIs, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// digitalCapture
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// Optional. The name of the user\"s OSS bucket to which the signing result is written. If this parameter is left empty, the result is written to an internal bucket of the service and returned through SignedFileUrl.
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
	// Optional. The complete object key of the signing result written to the user\"s bucket. This parameter must be provided together with TargetBucketName. It must start with ai-deepsign-signed/ and be a complete object name with an extension, not a directory prefix. The server does not append the _signed suffix or a trailing slash.
	//
	// example:
	//
	// ai-deepsign-signed/2026/photo.png
	TargetObjectKey *string `json:"TargetObjectKey,omitempty" xml:"TargetObjectKey,omitempty"`
	// The watermark content.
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

func (s *CreateWatermarkSignTaskRequest) GetIngredientFileUrl() *string {
	return s.IngredientFileUrl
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

func (s *CreateWatermarkSignTaskRequest) SetIngredientFileUrl(v string) *CreateWatermarkSignTaskRequest {
	s.IngredientFileUrl = &v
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
