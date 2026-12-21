// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateC2paSignTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowOverwrite(v bool) *CreateC2paSignTaskRequest
	GetAllowOverwrite() *bool
	SetBucketName(v string) *CreateC2paSignTaskRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *CreateC2paSignTaskRequest
	GetBucketRegionId() *string
	SetCawgCredentialId(v string) *CreateC2paSignTaskRequest
	GetCawgCredentialId() *string
	SetCustomAssertions(v string) *CreateC2paSignTaskRequest
	GetCustomAssertions() *string
	SetFileUrl(v string) *CreateC2paSignTaskRequest
	GetFileUrl() *string
	SetIngredientFileUrl(v string) *CreateC2paSignTaskRequest
	GetIngredientFileUrl() *string
	SetObjectKey(v string) *CreateC2paSignTaskRequest
	GetObjectKey() *string
	SetSoftwareAgent(v string) *CreateC2paSignTaskRequest
	GetSoftwareAgent() *string
	SetSourceType(v string) *CreateC2paSignTaskRequest
	GetSourceType() *string
	SetTargetBucketName(v string) *CreateC2paSignTaskRequest
	GetTargetBucketName() *string
	SetTargetBucketRegion(v string) *CreateC2paSignTaskRequest
	GetTargetBucketRegion() *string
	SetTargetObjectKey(v string) *CreateC2paSignTaskRequest
	GetTargetObjectKey() *string
}

type CreateC2paSignTaskRequest struct {
	// Specifies whether to allow overwriting when the target object already exists. This parameter is optional. The default value is false, which means the creation is rejected if the target object already exists. Set this parameter to true to allow overwriting existing objects, which supports in-place signing where the target object key can be the same as the source.
	//
	// example:
	//
	// false
	AllowOverwrite *bool `json:"AllowOverwrite,omitempty" xml:"AllowOverwrite,omitempty"`
	// The name of the user\"s OSS bucket where the source file is located. This parameter, together with BucketRegionId and ObjectKey, forms the bucket source. Either this parameter or FileUrl is required.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The region ID of the user\"s OSS bucket where the source file is located. This parameter, together with BucketName and ObjectKey, forms the bucket source. Either this parameter or FileUrl is required. Example: cn-hangzhou.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The ID of the certificate credential that the current account is authorized to use. This parameter is optional. When this parameter is specified, CAWG identity signing is enabled. If this parameter is left empty, standard C2PA signing is used.
	//
	// example:
	//
	// CAWG-DEMO
	CawgCredentialId *string `json:"CawgCredentialId,omitempty" xml:"CawgCredentialId,omitempty"`
	// The list of custom assertions. This parameter is optional. Pass a JSON array character string. The original JSON text can be up to 4,096 UTF-8 bytes in length and contain up to 64 assertions. Each item must and can only contain label and data. data supports any JSON value. Objects and arrays can be nested up to 5 levels deep. JSON integers must be within the signed 64-bit range. The assertions are written into the manifest of the signature file and can be read and authenticated for integrity by label. For detailed formats, limits, and examples, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// [{"label":"com.example.internal","data":{"meta_id":"emp001","generation":{"modelVersion":"2.1","count":3},"tags":["AI-generated","E-commerce"],"enabled":true,"optional":null}}]
	CustomAssertions *string `json:"CustomAssertions,omitempty" xml:"CustomAssertions,omitempty"`
	// The absolute HTTP or HTTPS URL of signature file to be signed. The URL can be up to 4,096 characters in length and cannot contain URL user info. The URL path must end with a .jpg, .jpeg, .png, .mp4, .flac, .m4a, .mp3, or .wav file name. Signature file extension is case-insensitive. The URL query is not used for file name identification. The source URL must be accessible by the service and directly return an HTTP 200 status code. Redirection is not supported. The size of a single file cannot exceed 800 MiB.
	//
	// example:
	//
	// https://example.com/images/photo.png?token=xxx
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The complete HTTP or HTTPS URL of the ingredient that the service can directly download. This parameter is optional. If this parameter is omitted, left empty, or if the ingredient download fails or exceeds the size limit, the signing continues as if no external ingredient was provided.
	//
	// example:
	//
	// https://example.com/images/photo.png?token=xxx
	IngredientFileUrl *string `json:"IngredientFileUrl,omitempty" xml:"IngredientFileUrl,omitempty"`
	// The object key of the source file in the user\"s OSS bucket. This parameter, together with BucketRegionId and BucketName, forms the bucket source. Either this parameter or FileUrl is required.
	//
	// example:
	//
	// ai-deepsign/example.png
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The name of the software that generated or processed the content. This parameter is optional. The value can be up to 128 characters in length, such as Example Studio 1.0. This software information is written into the content credentials of the signature file and is independent of SourceType and CustomAssertions.
	//
	// example:
	//
	// Alibaba Cloud Qwen ImageGen
	SoftwareAgent *string `json:"SoftwareAgent,omitempty" xml:"SoftwareAgent,omitempty"`
	// The content source type. This parameter is optional. The value can be up to 128 characters in length. It supports 19 short names and their corresponding complete HTTP URIs, and is case-sensitive. Examples include digitalCapture and trainedAlgorithmicMedia. The source declaration is written into the content credentials of the signature file. If this parameter is not specified, no additional source type is declared. The service denies invalid values during the creation phase. For the complete enumeration and URIs, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// trainedAlgorithmicMedia
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The name of the user\"s OSS bucket to which the signing result is written. This parameter is optional. If this parameter is empty, the result is written to an internal bucket of the service and returned through SignedFileUrl.
	//
	// example:
	//
	// example-target-bucket
	TargetBucketName *string `json:"TargetBucketName,omitempty" xml:"TargetBucketName,omitempty"`
	// The region ID of the target user\"s OSS bucket to which the signing result is written. This parameter is optional. If this parameter is empty, the source BucketRegionId is reused for same-region writes. For cross-region writes, this parameter must be explicitly specified.
	//
	// example:
	//
	// cn-shanghai
	TargetBucketRegion *string `json:"TargetBucketRegion,omitempty" xml:"TargetBucketRegion,omitempty"`
	// The complete object key of the signing artifact written to the user\"s bucket. This parameter is optional and must be provided together with TargetBucketName. It must start with ai-deepsign-signed/ and be a complete object name with an extension, not a directory prefix. The server does not append the _signed suffix or a trailing slash.
	//
	// example:
	//
	// ai-deepsign-signed/2026/photo.png
	TargetObjectKey *string `json:"TargetObjectKey,omitempty" xml:"TargetObjectKey,omitempty"`
}

func (s CreateC2paSignTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateC2paSignTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateC2paSignTaskRequest) GetAllowOverwrite() *bool {
	return s.AllowOverwrite
}

func (s *CreateC2paSignTaskRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateC2paSignTaskRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *CreateC2paSignTaskRequest) GetCawgCredentialId() *string {
	return s.CawgCredentialId
}

func (s *CreateC2paSignTaskRequest) GetCustomAssertions() *string {
	return s.CustomAssertions
}

func (s *CreateC2paSignTaskRequest) GetFileUrl() *string {
	return s.FileUrl
}

func (s *CreateC2paSignTaskRequest) GetIngredientFileUrl() *string {
	return s.IngredientFileUrl
}

func (s *CreateC2paSignTaskRequest) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *CreateC2paSignTaskRequest) GetSoftwareAgent() *string {
	return s.SoftwareAgent
}

func (s *CreateC2paSignTaskRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateC2paSignTaskRequest) GetTargetBucketName() *string {
	return s.TargetBucketName
}

func (s *CreateC2paSignTaskRequest) GetTargetBucketRegion() *string {
	return s.TargetBucketRegion
}

func (s *CreateC2paSignTaskRequest) GetTargetObjectKey() *string {
	return s.TargetObjectKey
}

func (s *CreateC2paSignTaskRequest) SetAllowOverwrite(v bool) *CreateC2paSignTaskRequest {
	s.AllowOverwrite = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetBucketName(v string) *CreateC2paSignTaskRequest {
	s.BucketName = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetBucketRegionId(v string) *CreateC2paSignTaskRequest {
	s.BucketRegionId = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetCawgCredentialId(v string) *CreateC2paSignTaskRequest {
	s.CawgCredentialId = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetCustomAssertions(v string) *CreateC2paSignTaskRequest {
	s.CustomAssertions = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetFileUrl(v string) *CreateC2paSignTaskRequest {
	s.FileUrl = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetIngredientFileUrl(v string) *CreateC2paSignTaskRequest {
	s.IngredientFileUrl = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetObjectKey(v string) *CreateC2paSignTaskRequest {
	s.ObjectKey = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetSoftwareAgent(v string) *CreateC2paSignTaskRequest {
	s.SoftwareAgent = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetSourceType(v string) *CreateC2paSignTaskRequest {
	s.SourceType = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetTargetBucketName(v string) *CreateC2paSignTaskRequest {
	s.TargetBucketName = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetTargetBucketRegion(v string) *CreateC2paSignTaskRequest {
	s.TargetBucketRegion = &v
	return s
}

func (s *CreateC2paSignTaskRequest) SetTargetObjectKey(v string) *CreateC2paSignTaskRequest {
	s.TargetObjectKey = &v
	return s
}

func (s *CreateC2paSignTaskRequest) Validate() error {
	return dara.Validate(s)
}
