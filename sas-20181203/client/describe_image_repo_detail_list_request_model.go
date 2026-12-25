// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageRepoDetailListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeImageRepoDetailListRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *DescribeImageRepoDetailListRequest
	GetCurrentPage() *int32
	SetLogicalExp(v string) *DescribeImageRepoDetailListRequest
	GetLogicalExp() *string
	SetPageSize(v int32) *DescribeImageRepoDetailListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageRepoDetailListRequest
	GetResourceDirectoryAccountId() *int64
	SetSortField(v string) *DescribeImageRepoDetailListRequest
	GetSortField() *string
	SetSortOrder(v string) *DescribeImageRepoDetailListRequest
	GetSortOrder() *string
}

type DescribeImageRepoDetailListRequest struct {
	// Specifies the conditions for searching assets. This parameter is in JSON format and includes the following fields:
	//
	// - **name**: The search field.
	//
	// - **value**: The value of the search field.
	//
	// - **logicalExp**: The logical relationship among multiple search field values. Valid values:
	//
	//     - **OR**: Indicates an OR relationship among multiple search field values.
	//
	//     - **AND**: Indicates an AND relationship among multiple search field values.
	//
	// > You can call the [DescribeImageRepoCriteria](~~DescribeImageRepoCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// [{"name":"vulStatus","value":"YES","logicalExp":"AND"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the logical relationship among multiple search conditions. Valid values:
	//
	// - **OR**: Indicates an OR relationship among multiple search conditions.
	//
	// - **AND**: Indicates an AND relationship among multiple search conditions.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// The maximum number of entries to return on each page in paging. The default number of entries per page is 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The sort field. Valid values: HAS_RISK_IMAGE_COUNT, VUL_COUNT, and HC_COUNT. If this parameter is not specified, the repositories are sorted in descending order of repository name.
	//
	// example:
	//
	// HAS_RISK_IMAGE_COUNT
	SortField *string `json:"SortField,omitempty" xml:"SortField,omitempty"`
	// The sort order. Valid values: ASC and DESC. Default value: DESC when SortField is specified.
	//
	// example:
	//
	// DESC
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s DescribeImageRepoDetailListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageRepoDetailListRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageRepoDetailListRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeImageRepoDetailListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageRepoDetailListRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *DescribeImageRepoDetailListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageRepoDetailListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageRepoDetailListRequest) GetSortField() *string {
	return s.SortField
}

func (s *DescribeImageRepoDetailListRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeImageRepoDetailListRequest) SetCriteria(v string) *DescribeImageRepoDetailListRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetCurrentPage(v int32) *DescribeImageRepoDetailListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetLogicalExp(v string) *DescribeImageRepoDetailListRequest {
	s.LogicalExp = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetPageSize(v int32) *DescribeImageRepoDetailListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageRepoDetailListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetSortField(v string) *DescribeImageRepoDetailListRequest {
	s.SortField = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) SetSortOrder(v string) *DescribeImageRepoDetailListRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeImageRepoDetailListRequest) Validate() error {
	return dara.Validate(s)
}
