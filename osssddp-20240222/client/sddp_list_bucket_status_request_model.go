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
	// Filters buckets by Data Security Center authorization status. Valid values:
	//
	// - 1: Queries buckets for which an identification task is created. This is suitable for verifying covered assets.
	//
	// - 0: Queries buckets for which no identification task is created. This is suitable for identifying coverage gaps.
	//
	// If this parameter is not specified, all statuses are queried.
	//
	// example:
	//
	// 1
	AuthStatus *int32 `json:"AuthStatus,omitempty" xml:"AuthStatus,omitempty"`
	// Filters buckets by name using partial match. If this parameter is left empty, all status records in the region are queried.
	//
	// example:
	//
	// example
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The OSS region ID of the bucket. Select this region when you call the operation.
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
	// The language of the localized text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return per page. Valid values: 1 to 100. Default value: 20.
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
