// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateC2paBucketSignTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *CreateC2paBucketSignTaskRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *CreateC2paBucketSignTaskRequest
	GetBucketRegionId() *string
	SetCustomAssertions(v string) *CreateC2paBucketSignTaskRequest
	GetCustomAssertions() *string
	SetSoftwareAgent(v string) *CreateC2paBucketSignTaskRequest
	GetSoftwareAgent() *string
	SetSourcePrefix(v string) *CreateC2paBucketSignTaskRequest
	GetSourcePrefix() *string
	SetSourceType(v string) *CreateC2paBucketSignTaskRequest
	GetSourceType() *string
}

type CreateC2paBucketSignTaskRequest struct {
	// The name of the OSS bucket. The name must be 3 to 63 characters in length. Before you call this operation, you must authorize the service-linked role AliyunServiceRoleForAIDeepSign to read the source files, and access and write the signing results and reports.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The region of the OSS bucket. The value can be up to 64 characters in length and must match the actual region of the bucket. Example: cn-hangzhou.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The optional list of custom assertions. Pass a JSON array character string. The original JSON text can be up to 4,096 UTF-8 bytes in length and contain up to 64 assertions. Each item must and can only contain label and data. data supports any JSON value. Objects and arrays can be nested up to 5 levels deep, and JSON integers must be within the signed 64-bit range. The assertions are written into the manifest of the signature file and can be read and authenticated for integrity by label. Each file in the same batch uses the same set of assertions. The content saved during creation continues to be used after the task is paused and resumed. For detailed formats, limits, and examples, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// [{"label":"com.example.internal","data":{"meta_id":"emp001","generation":{"modelVersion":"2.1","count":3},"tags":["AI-generated","E-commerce"],"enabled":true,"optional":null}}]
	CustomAssertions *string `json:"CustomAssertions,omitempty" xml:"CustomAssertions,omitempty"`
	// The optional name of the software that generates or processes the content. The value can be up to 128 characters in length. Example: Example Studio 1.0. This software information is written into the content credential of the signature file. Each file in the same batch uses the value saved when the task is created. The original value is retained after the task is paused and resumed.
	//
	// example:
	//
	// Adobe Photoshop 25.0
	SoftwareAgent *string `json:"SoftwareAgent,omitempty" xml:"SoftwareAgent,omitempty"`
	// The prefix of the objects to be processed. The prefix can be up to 1,023 UTF-8 bytes in length and must be ai-deepsign/ or its subdirectory. If the trailing / is missing, the service automatically appends it, and the completed prefix must also meet the length limit. The service recursively processes non-directory objects under this prefix and supports .jpg, .jpeg, .png, .mp4, .flac, .m4a, .mp3, and .wav extensions, which are case-insensitive. Scanning the root directory of the bucket is not allowed, and the prefix cannot overlap with the output prefix ai-deepsign-signed/.
	//
	// This parameter is required.
	//
	// example:
	//
	// ai-deepsign/images/
	SourcePrefix *string `json:"SourcePrefix,omitempty" xml:"SourcePrefix,omitempty"`
	// The optional content source type. The value can be up to 128 characters in length. It supports 19 short names and their corresponding full HTTP URIs, which are case-sensitive. Examples: digitalCapture and trainedAlgorithmicMedia. The source declaration is written into the content credential of the signature file. Each file in the same batch uses the value saved when the task is created. If this parameter is left empty, no additional declaration is made. The service denies invalid values during the creation phase. For the complete enumeration and URIs, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// digitalCapture
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s CreateC2paBucketSignTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateC2paBucketSignTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateC2paBucketSignTaskRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateC2paBucketSignTaskRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *CreateC2paBucketSignTaskRequest) GetCustomAssertions() *string {
	return s.CustomAssertions
}

func (s *CreateC2paBucketSignTaskRequest) GetSoftwareAgent() *string {
	return s.SoftwareAgent
}

func (s *CreateC2paBucketSignTaskRequest) GetSourcePrefix() *string {
	return s.SourcePrefix
}

func (s *CreateC2paBucketSignTaskRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateC2paBucketSignTaskRequest) SetBucketName(v string) *CreateC2paBucketSignTaskRequest {
	s.BucketName = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) SetBucketRegionId(v string) *CreateC2paBucketSignTaskRequest {
	s.BucketRegionId = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) SetCustomAssertions(v string) *CreateC2paBucketSignTaskRequest {
	s.CustomAssertions = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) SetSoftwareAgent(v string) *CreateC2paBucketSignTaskRequest {
	s.SoftwareAgent = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) SetSourcePrefix(v string) *CreateC2paBucketSignTaskRequest {
	s.SourcePrefix = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) SetSourceType(v string) *CreateC2paBucketSignTaskRequest {
	s.SourceType = &v
	return s
}

func (s *CreateC2paBucketSignTaskRequest) Validate() error {
	return dara.Validate(s)
}
