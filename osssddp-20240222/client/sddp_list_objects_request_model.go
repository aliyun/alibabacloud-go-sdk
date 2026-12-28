// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListObjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpListObjectsRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpListObjectsRequest
	GetBucketRegionId() *string
	SetCurrentPage(v int32) *SddpListObjectsRequest
	GetCurrentPage() *int32
	SetFileCategoryCode(v int64) *SddpListObjectsRequest
	GetFileCategoryCode() *int64
	SetLang(v string) *SddpListObjectsRequest
	GetLang() *string
	SetName(v string) *SddpListObjectsRequest
	GetName() *string
	SetOrderBy(v string) *SddpListObjectsRequest
	GetOrderBy() *string
	SetPageSize(v int32) *SddpListObjectsRequest
	GetPageSize() *int32
	SetRiskLevels(v string) *SddpListObjectsRequest
	GetRiskLevels() *string
	SetRuleIds(v string) *SddpListObjectsRequest
	GetRuleIds() *string
}

type SddpListObjectsRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region where the bucket resides. Specify this region when you call this operation.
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
	// The file category code. You can call the SddpListFileCategories operation to obtain the available codes and names, and then use a code to filter objects of a specific category. If this parameter is not specified, objects of all file categories are queried.
	//
	// example:
	//
	// 3
	FileCategoryCode *int64 `json:"FileCategoryCode,omitempty" xml:"FileCategoryCode,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Filters results by performing a contains match on the object name. The value can be up to 4,096 characters in length.
	//
	// example:
	//
	// reports/
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The sorting format consists of a field name, a space, and a direction. asc indicates ascending order, and desc indicates descending order. Sort by Size to view larger objects, by SensitiveCount to view objects that contain more sensitive data, and by RuleCount to view objects with more rule hits. If multiple objects hit the same value, they are sorted in ascending order by object name.
	//
	// example:
	//
	// Size desc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The maximum number of entries to return per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters results by the risk level ID of the object. ID 1 corresponds to S0, and IDs 2 to 11 correspond to S1 to S10 in sequence. Separate multiple IDs with commas (,). For example, you can set this parameter to 3,4 to query objects at the S2 or S3 risk level. If this parameter is not specified, no risk level filter is applied.
	//
	// example:
	//
	// 2,3
	RiskLevels *string `json:"RiskLevels,omitempty" xml:"RiskLevels,omitempty"`
	// Filters results by the IDs of the matched recognition rules. Separate multiple numeric IDs with commas (,). Objects that match any of the specified rules are returned.
	//
	// example:
	//
	// 2601,2602
	RuleIds *string `json:"RuleIds,omitempty" xml:"RuleIds,omitempty"`
}

func (s SddpListObjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListObjectsRequest) GoString() string {
	return s.String()
}

func (s *SddpListObjectsRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListObjectsRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpListObjectsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListObjectsRequest) GetFileCategoryCode() *int64 {
	return s.FileCategoryCode
}

func (s *SddpListObjectsRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListObjectsRequest) GetName() *string {
	return s.Name
}

func (s *SddpListObjectsRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *SddpListObjectsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListObjectsRequest) GetRiskLevels() *string {
	return s.RiskLevels
}

func (s *SddpListObjectsRequest) GetRuleIds() *string {
	return s.RuleIds
}

func (s *SddpListObjectsRequest) SetBucketName(v string) *SddpListObjectsRequest {
	s.BucketName = &v
	return s
}

func (s *SddpListObjectsRequest) SetBucketRegionId(v string) *SddpListObjectsRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpListObjectsRequest) SetCurrentPage(v int32) *SddpListObjectsRequest {
	s.CurrentPage = &v
	return s
}

func (s *SddpListObjectsRequest) SetFileCategoryCode(v int64) *SddpListObjectsRequest {
	s.FileCategoryCode = &v
	return s
}

func (s *SddpListObjectsRequest) SetLang(v string) *SddpListObjectsRequest {
	s.Lang = &v
	return s
}

func (s *SddpListObjectsRequest) SetName(v string) *SddpListObjectsRequest {
	s.Name = &v
	return s
}

func (s *SddpListObjectsRequest) SetOrderBy(v string) *SddpListObjectsRequest {
	s.OrderBy = &v
	return s
}

func (s *SddpListObjectsRequest) SetPageSize(v int32) *SddpListObjectsRequest {
	s.PageSize = &v
	return s
}

func (s *SddpListObjectsRequest) SetRiskLevels(v string) *SddpListObjectsRequest {
	s.RiskLevels = &v
	return s
}

func (s *SddpListObjectsRequest) SetRuleIds(v string) *SddpListObjectsRequest {
	s.RuleIds = &v
	return s
}

func (s *SddpListObjectsRequest) Validate() error {
	return dara.Validate(s)
}
