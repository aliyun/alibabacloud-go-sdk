// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListDashboardBucketsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpListDashboardBucketsRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpListDashboardBucketsRequest
	GetBucketRegionId() *string
	SetCurrentPage(v int32) *SddpListDashboardBucketsRequest
	GetCurrentPage() *int32
	SetLang(v string) *SddpListDashboardBucketsRequest
	GetLang() *string
	SetOrderBy(v string) *SddpListDashboardBucketsRequest
	GetOrderBy() *string
	SetPageSize(v int32) *SddpListDashboardBucketsRequest
	GetPageSize() *int32
	SetRiskLevels(v string) *SddpListDashboardBucketsRequest
	GetRiskLevels() *string
	SetSearchKey(v string) *SddpListDashboardBucketsRequest
	GetSearchKey() *string
}

type SddpListDashboardBucketsRequest struct {
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// example:
	//
	// SensitiveCount desc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// example:
	//
	// 2,3
	RiskLevels *string `json:"RiskLevels,omitempty" xml:"RiskLevels,omitempty"`
	// example:
	//
	// example
	SearchKey *string `json:"SearchKey,omitempty" xml:"SearchKey,omitempty"`
}

func (s SddpListDashboardBucketsRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListDashboardBucketsRequest) GoString() string {
	return s.String()
}

func (s *SddpListDashboardBucketsRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListDashboardBucketsRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpListDashboardBucketsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListDashboardBucketsRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListDashboardBucketsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *SddpListDashboardBucketsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListDashboardBucketsRequest) GetRiskLevels() *string {
	return s.RiskLevels
}

func (s *SddpListDashboardBucketsRequest) GetSearchKey() *string {
	return s.SearchKey
}

func (s *SddpListDashboardBucketsRequest) SetBucketName(v string) *SddpListDashboardBucketsRequest {
	s.BucketName = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetBucketRegionId(v string) *SddpListDashboardBucketsRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetCurrentPage(v int32) *SddpListDashboardBucketsRequest {
	s.CurrentPage = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetLang(v string) *SddpListDashboardBucketsRequest {
	s.Lang = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetOrderBy(v string) *SddpListDashboardBucketsRequest {
	s.OrderBy = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetPageSize(v int32) *SddpListDashboardBucketsRequest {
	s.PageSize = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetRiskLevels(v string) *SddpListDashboardBucketsRequest {
	s.RiskLevels = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) SetSearchKey(v string) *SddpListDashboardBucketsRequest {
	s.SearchKey = &v
	return s
}

func (s *SddpListDashboardBucketsRequest) Validate() error {
	return dara.Validate(s)
}
