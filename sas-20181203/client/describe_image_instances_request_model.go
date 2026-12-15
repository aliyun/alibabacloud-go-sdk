// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeImageInstancesRequest
	GetCriteria() *string
	SetCurrentPage(v int32) *DescribeImageInstancesRequest
	GetCurrentPage() *int32
	SetLogicalExp(v string) *DescribeImageInstancesRequest
	GetLogicalExp() *string
	SetPageSize(v int32) *DescribeImageInstancesRequest
	GetPageSize() *int32
	SetScanned(v bool) *DescribeImageInstancesRequest
	GetScanned() *bool
	SetSortField(v string) *DescribeImageInstancesRequest
	GetSortField() *string
	SetSortOrder(v string) *DescribeImageInstancesRequest
	GetSortOrder() *string
}

type DescribeImageInstancesRequest struct {
	// Sets the conditions for searching assets. This parameter is in JSON format and includes the following fields:
	//
	// - **name**: The search field.
	//
	// - **value**: The value of the search field.
	//
	// - **logicalExp**: The logical relationship between multiple values of the search field. Valid values:
	//
	//     - **OR**: The logical relationship between multiple values is OR.
	//
	//     - **AND**: The logical relationship between multiple values is AND.
	//
	// > You can call the [DescribeImageCriteria](~~DescribeImageCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// [{"name":"instanceId","value":"390100182","logicalExp":"AND"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The page number of the page to return. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Sets the logical relationship between multiple search conditions. Valid values:
	//
	// - **OR**: The logical relationship between multiple search conditions is OR.
	//
	// - **AND**: The logical relationship between multiple search conditions is AND.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// The maximum number of entries to return on each page in a paging query. Default value: 20. If this parameter is left empty, 20 entries are returned by default. Do not leave this parameter empty.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether the image has been scanned. Valid values:
	//
	// - **true**: Scanned.
	//
	// - **false**: Not scanned.
	//
	// example:
	//
	// true
	Scanned *bool `json:"Scanned,omitempty" xml:"Scanned,omitempty"`
	// The sort field. Valid values: ALARM_COUNT, VUL_COUNT, HC_COUNT, and LAST_SUCCESSFUL_SCAN_TIME. If this parameter is not specified, the images are sorted in descending order of update time.
	//
	// example:
	//
	// LAST_SUCCESSFUL_SCAN_TIME
	SortField *string `json:"SortField,omitempty" xml:"SortField,omitempty"`
	// The sort order. Valid values: ASC and DESC. This parameter must be specified together with SortField. If SortField is specified and this parameter is not, the default value is DESC.
	//
	// example:
	//
	// DESC
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s DescribeImageInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageInstancesRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeImageInstancesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageInstancesRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *DescribeImageInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageInstancesRequest) GetScanned() *bool {
	return s.Scanned
}

func (s *DescribeImageInstancesRequest) GetSortField() *string {
	return s.SortField
}

func (s *DescribeImageInstancesRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeImageInstancesRequest) SetCriteria(v string) *DescribeImageInstancesRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetCurrentPage(v int32) *DescribeImageInstancesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetLogicalExp(v string) *DescribeImageInstancesRequest {
	s.LogicalExp = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetPageSize(v int32) *DescribeImageInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetScanned(v bool) *DescribeImageInstancesRequest {
	s.Scanned = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetSortField(v string) *DescribeImageInstancesRequest {
	s.SortField = &v
	return s
}

func (s *DescribeImageInstancesRequest) SetSortOrder(v string) *DescribeImageInstancesRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeImageInstancesRequest) Validate() error {
	return dara.Validate(s)
}
