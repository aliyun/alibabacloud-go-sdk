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
	// The file category code. You can call the SddpListFileCategories operation to obtain the available codes and names, and then use a code to filter objects of a specific category. If this parameter is not specified, objects of all file categories are queried.
	//
	// example:
	//
	// 3
	FileCategoryCode *int64 `json:"FileCategoryCode,omitempty" xml:"FileCategoryCode,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Filters objects by matching a substring in the object name. The maximum length is 4,096 characters.
	//
	// example:
	//
	// reports/
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The sorting format consists of a field name, a space, and a direction. asc indicates ascending order, and desc indicates descending order. Sorting by Size is used to view larger objects, sorting by SensitiveCount is used to view objects with more sensitive data, and sorting by RuleCount is used to view objects with more rule hits. Objects with the same value are sorted in ascending order of object name.
	//
	// example:
	//
	// Size desc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The maximum number of records to return per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters objects by risk level ID. ID 1 corresponds to S0, and IDs 2 to 11 correspond to S1 to S10 in sequence. Separate multiple IDs with commas (,). For example, 3,4 queries objects with a risk level of S2 or S3. If this parameter is not specified, risk levels are not limited.
	//
	// example:
	//
	// 2,3
	RiskLevels *string `json:"RiskLevels,omitempty" xml:"RiskLevels,omitempty"`
	// Filters objects by the IDs of the hit recognition rules. Separate multiple numeric IDs with commas (,). Objects that hit any of the specified rules are selected.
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
