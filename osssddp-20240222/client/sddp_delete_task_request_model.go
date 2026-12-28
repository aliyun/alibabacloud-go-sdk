// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDeleteTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpDeleteTaskRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpDeleteTaskRequest
	GetBucketRegionId() *string
	SetId(v int64) *SddpDeleteTaskRequest
	GetId() *int64
	SetLang(v string) *SddpDeleteTaskRequest
	GetLang() *string
}

type SddpDeleteTaskRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the region where the OSS bucket resides. Specify this region when you call the API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The ID of the recognition task. The value must match the task in the specified region and bucket.
	//
	// example:
	//
	// 452801
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpDeleteTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpDeleteTaskRequest) GoString() string {
	return s.String()
}

func (s *SddpDeleteTaskRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpDeleteTaskRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpDeleteTaskRequest) GetId() *int64 {
	return s.Id
}

func (s *SddpDeleteTaskRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpDeleteTaskRequest) SetBucketName(v string) *SddpDeleteTaskRequest {
	s.BucketName = &v
	return s
}

func (s *SddpDeleteTaskRequest) SetBucketRegionId(v string) *SddpDeleteTaskRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpDeleteTaskRequest) SetId(v int64) *SddpDeleteTaskRequest {
	s.Id = &v
	return s
}

func (s *SddpDeleteTaskRequest) SetLang(v string) *SddpDeleteTaskRequest {
	s.Lang = &v
	return s
}

func (s *SddpDeleteTaskRequest) Validate() error {
	return dara.Validate(s)
}
