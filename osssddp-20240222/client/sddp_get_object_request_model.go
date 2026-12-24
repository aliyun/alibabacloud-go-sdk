// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpGetObjectRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpGetObjectRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpGetObjectRequest
	GetLang() *string
	SetObjectName(v string) *SddpGetObjectRequest
	GetObjectName() *string
}

type SddpGetObjectRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the region where the bucket resides. Specify this region when you call the operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language of the localizable text in the response. Common values include zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The full name of the object, also known as the object key. The name is case-sensitive and can be up to 4,096 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// reports/2026/summary.pdf
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
}

func (s SddpGetObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetObjectRequest) GoString() string {
	return s.String()
}

func (s *SddpGetObjectRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetObjectRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpGetObjectRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetObjectRequest) GetObjectName() *string {
	return s.ObjectName
}

func (s *SddpGetObjectRequest) SetBucketName(v string) *SddpGetObjectRequest {
	s.BucketName = &v
	return s
}

func (s *SddpGetObjectRequest) SetBucketRegionId(v string) *SddpGetObjectRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpGetObjectRequest) SetLang(v string) *SddpGetObjectRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetObjectRequest) SetObjectName(v string) *SddpGetObjectRequest {
	s.ObjectName = &v
	return s
}

func (s *SddpGetObjectRequest) Validate() error {
	return dara.Validate(s)
}
