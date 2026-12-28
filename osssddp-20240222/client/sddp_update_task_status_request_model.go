// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTaskStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpUpdateTaskStatusRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpUpdateTaskStatusRequest
	GetBucketRegionId() *string
	SetId(v int64) *SddpUpdateTaskStatusRequest
	GetId() *int64
	SetLang(v string) *SddpUpdateTaskStatusRequest
	GetLang() *string
	SetStatus(v int32) *SddpUpdateTaskStatusRequest
	GetStatus() *int32
}

type SddpUpdateTaskStatusRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the region where the OSS bucket resides. Select this region when you call this operation.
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
	// The language of the localizable text in the response. Common values include zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Sets the scheduling status of the periodic task. A value of `1` indicates that the task is enabled or resumed, and subsequent tasks are scheduled based on the original cycle. A value of `2` indicates that the task is paused to temporarily stop scanning. Pausing prevents subsequent periodic runs and stops subtasks that are still being created or running.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SddpUpdateTaskStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTaskStatusRequest) GoString() string {
	return s.String()
}

func (s *SddpUpdateTaskStatusRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpUpdateTaskStatusRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpUpdateTaskStatusRequest) GetId() *int64 {
	return s.Id
}

func (s *SddpUpdateTaskStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpUpdateTaskStatusRequest) GetStatus() *int32 {
	return s.Status
}

func (s *SddpUpdateTaskStatusRequest) SetBucketName(v string) *SddpUpdateTaskStatusRequest {
	s.BucketName = &v
	return s
}

func (s *SddpUpdateTaskStatusRequest) SetBucketRegionId(v string) *SddpUpdateTaskStatusRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpUpdateTaskStatusRequest) SetId(v int64) *SddpUpdateTaskStatusRequest {
	s.Id = &v
	return s
}

func (s *SddpUpdateTaskStatusRequest) SetLang(v string) *SddpUpdateTaskStatusRequest {
	s.Lang = &v
	return s
}

func (s *SddpUpdateTaskStatusRequest) SetStatus(v int32) *SddpUpdateTaskStatusRequest {
	s.Status = &v
	return s
}

func (s *SddpUpdateTaskStatusRequest) Validate() error {
	return dara.Validate(s)
}
