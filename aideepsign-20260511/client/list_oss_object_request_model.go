// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOssObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *ListOssObjectRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *ListOssObjectRequest
	GetBucketRegionId() *string
	SetSourcePrefix(v string) *ListOssObjectRequest
	GetSourcePrefix() *string
}

type ListOssObjectRequest struct {
	// The name of the user\"s OSS bucket. You must authorize the service-linked role AliyunServiceRoleForAIDeepSign to access the bucket in advance.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The region of the user\"s OSS bucket. It must match the actual region of the bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The prefix of the input directory. Valid values are ai-deepsign/ or its subdirectories. If the trailing slash is omitted, the service appends it before querying. The maximum length after appending is 1,023 UTF-8 bytes.
	//
	// This parameter is required.
	//
	// example:
	//
	// ai-deepsign/images/
	SourcePrefix *string `json:"SourcePrefix,omitempty" xml:"SourcePrefix,omitempty"`
}

func (s ListOssObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOssObjectRequest) GoString() string {
	return s.String()
}

func (s *ListOssObjectRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *ListOssObjectRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *ListOssObjectRequest) GetSourcePrefix() *string {
	return s.SourcePrefix
}

func (s *ListOssObjectRequest) SetBucketName(v string) *ListOssObjectRequest {
	s.BucketName = &v
	return s
}

func (s *ListOssObjectRequest) SetBucketRegionId(v string) *ListOssObjectRequest {
	s.BucketRegionId = &v
	return s
}

func (s *ListOssObjectRequest) SetSourcePrefix(v string) *ListOssObjectRequest {
	s.SourcePrefix = &v
	return s
}

func (s *ListOssObjectRequest) Validate() error {
	return dara.Validate(s)
}
