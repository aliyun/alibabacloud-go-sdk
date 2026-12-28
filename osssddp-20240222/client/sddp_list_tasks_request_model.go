// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketRegionId(v string) *SddpListTasksRequest
	GetBucketRegionId() *string
	SetCurrentPage(v int32) *SddpListTasksRequest
	GetCurrentPage() *int32
	SetLang(v string) *SddpListTasksRequest
	GetLang() *string
	SetName(v string) *SddpListTasksRequest
	GetName() *string
	SetPageSize(v int32) *SddpListTasksRequest
	GetPageSize() *int32
}

type SddpListTasksRequest struct {
	// The ID of the OSS region to which the bucket belongs. Specify this region when you call this operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The keyword used to filter tasks by fuzzy match on the task name. The task name usually corresponds to the bucket name.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The maximum number of entries to return per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s SddpListTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListTasksRequest) GoString() string {
	return s.String()
}

func (s *SddpListTasksRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpListTasksRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListTasksRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListTasksRequest) GetName() *string {
	return s.Name
}

func (s *SddpListTasksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListTasksRequest) SetBucketRegionId(v string) *SddpListTasksRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpListTasksRequest) SetCurrentPage(v int32) *SddpListTasksRequest {
	s.CurrentPage = &v
	return s
}

func (s *SddpListTasksRequest) SetLang(v string) *SddpListTasksRequest {
	s.Lang = &v
	return s
}

func (s *SddpListTasksRequest) SetName(v string) *SddpListTasksRequest {
	s.Name = &v
	return s
}

func (s *SddpListTasksRequest) SetPageSize(v int32) *SddpListTasksRequest {
	s.PageSize = &v
	return s
}

func (s *SddpListTasksRequest) Validate() error {
	return dara.Validate(s)
}
