// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpGetTaskRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpGetTaskRequest
	GetBucketRegionId() *string
	SetId(v int64) *SddpGetTaskRequest
	GetId() *int64
	SetLang(v string) *SddpGetTaskRequest
	GetLang() *string
}

type SddpGetTaskRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region to which the bucket belongs. Select this region when you call the operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The ID of the recognition task. If specified, the ID must match the task in the specified region and bucket.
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

func (s SddpGetTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetTaskRequest) GoString() string {
	return s.String()
}

func (s *SddpGetTaskRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetTaskRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpGetTaskRequest) GetId() *int64 {
	return s.Id
}

func (s *SddpGetTaskRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetTaskRequest) SetBucketName(v string) *SddpGetTaskRequest {
	s.BucketName = &v
	return s
}

func (s *SddpGetTaskRequest) SetBucketRegionId(v string) *SddpGetTaskRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpGetTaskRequest) SetId(v int64) *SddpGetTaskRequest {
	s.Id = &v
	return s
}

func (s *SddpGetTaskRequest) SetLang(v string) *SddpGetTaskRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetTaskRequest) Validate() error {
	return dara.Validate(s)
}
