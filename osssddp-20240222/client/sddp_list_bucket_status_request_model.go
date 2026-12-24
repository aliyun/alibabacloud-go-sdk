// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListBucketStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthStatus(v int32) *SddpListBucketStatusRequest
	GetAuthStatus() *int32
	SetBucketName(v string) *SddpListBucketStatusRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpListBucketStatusRequest
	GetBucketRegionId() *string
	SetCurrentPage(v int32) *SddpListBucketStatusRequest
	GetCurrentPage() *int32
	SetLang(v string) *SddpListBucketStatusRequest
	GetLang() *string
	SetPageSize(v int32) *SddpListBucketStatusRequest
	GetPageSize() *int32
}

type SddpListBucketStatusRequest struct {
	// Filters buckets by the Data Security Center authorization status. A value of `1` queries buckets for which recognition tasks are created, which is suitable for verifying covered assets. A value of `0` queries buckets for which no recognition tasks are created, which is suitable for identifying coverage gaps. If omitted, all statuses are queried.
	//
	// example:
	//
	// 1
	AuthStatus *int32 `json:"AuthStatus,omitempty" xml:"AuthStatus,omitempty"`
	// Filters buckets by inclusion matching on the bucket name. If left empty, all status records in the region are queried.
	//
	// example:
	//
	// example
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region to which the bucket belongs. Select this region when you call the operation.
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
	// The language of the localized text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s SddpListBucketStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListBucketStatusRequest) GoString() string {
	return s.String()
}

func (s *SddpListBucketStatusRequest) GetAuthStatus() *int32 {
	return s.AuthStatus
}

func (s *SddpListBucketStatusRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListBucketStatusRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpListBucketStatusRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListBucketStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListBucketStatusRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListBucketStatusRequest) SetAuthStatus(v int32) *SddpListBucketStatusRequest {
	s.AuthStatus = &v
	return s
}

func (s *SddpListBucketStatusRequest) SetBucketName(v string) *SddpListBucketStatusRequest {
	s.BucketName = &v
	return s
}

func (s *SddpListBucketStatusRequest) SetBucketRegionId(v string) *SddpListBucketStatusRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpListBucketStatusRequest) SetCurrentPage(v int32) *SddpListBucketStatusRequest {
	s.CurrentPage = &v
	return s
}

func (s *SddpListBucketStatusRequest) SetLang(v string) *SddpListBucketStatusRequest {
	s.Lang = &v
	return s
}

func (s *SddpListBucketStatusRequest) SetPageSize(v int32) *SddpListBucketStatusRequest {
	s.PageSize = &v
	return s
}

func (s *SddpListBucketStatusRequest) Validate() error {
	return dara.Validate(s)
}
