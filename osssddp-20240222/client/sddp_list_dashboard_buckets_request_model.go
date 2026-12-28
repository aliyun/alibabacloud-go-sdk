// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListDashboardBucketsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsyncQuery(v bool) *SddpListDashboardBucketsRequest
	GetAsyncQuery() *bool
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
	// Specifies whether to perform an asynchronous query. By default, the query is synchronous. If you set this parameter to true and the SyncStatus is Processing, poll the API with the same parameters.
	AsyncQuery *bool `json:"AsyncQuery,omitempty" xml:"AsyncQuery,omitempty"`
	// Limits the scope of recognition results by the exact bucket name. If omitted, all eligible buckets in the region are queried.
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
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The sorting format, which consists of a field name, a space, and a direction. Use asc for ascending order and desc for descending order. Sort by RiskLevelId to prioritize high-risk buckets, by SensitiveCount to locate buckets with more sensitive objects, or by LastFinishTime to view recently scanned buckets. If omitted, the results are sorted by SensitiveCount in descending order, and then by name in ascending order for identical values.
	//
	// example:
	//
	// SensitiveCount desc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters by the highest risk level ID of the bucket. ID 1 corresponds to S0, and IDs 2 to 11 correspond to S1 to S10 in sequence. Separate multiple IDs with commas (,). For example, 3,4 queries S2 or S3. If omitted, no risk level is specified.
	//
	// example:
	//
	// 2,3
	RiskLevels *string `json:"RiskLevels,omitempty" xml:"RiskLevels,omitempty"`
	// Matches by the inclusion of the keyword in the bucket name. Maximum length: 4,096 characters.
	//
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

func (s *SddpListDashboardBucketsRequest) GetAsyncQuery() *bool {
	return s.AsyncQuery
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

func (s *SddpListDashboardBucketsRequest) SetAsyncQuery(v bool) *SddpListDashboardBucketsRequest {
	s.AsyncQuery = &v
	return s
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
