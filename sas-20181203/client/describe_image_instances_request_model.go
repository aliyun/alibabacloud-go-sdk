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
}

type DescribeImageInstancesRequest struct {
	// Specifies the conditions for searching assets. This parameter is in JSON format and contains the following fields:
	//
	// - **name**: The search criterion.
	//
	// - **value**: The value of the search criterion.
	//
	// - **logicalExp**: The logical relationship among multiple search criterion values. Valid values:
	//
	//     - **OR**: indicates that the logical relationship among multiple search criterion values is **OR**.
	//
	//     - **AND**: indicates that the logical relationship among multiple search criterion values is **AND**.
	//
	// > You can call the [DescribeImageCriteria](~~DescribeImageCriteria~~) operation to query the supported search criteria.
	//
	// example:
	//
	// [{"name":"instanceId","value":"390100182","logicalExp":"AND"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// Specifies the page number of the page to return. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the logical relationship among multiple search criteria. Valid values:
	//
	// - **OR**: indicates that the logical relationship among multiple search criteria is **OR**.
	//
	// - **AND**: indicates that the logical relationship among multiple search criteria is **AND**.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// Specifies the maximum number of entries to return on each page in a paging query. The default number of entries returned per page is 20. If the PageSize parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether the image has been scanned. Valid values:
	//
	// - **true**: The image has been scanned.
	//
	// - **false**: The image has not been scanned.
	//
	// example:
	//
	// true
	Scanned *bool `json:"Scanned,omitempty" xml:"Scanned,omitempty"`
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

func (s *DescribeImageInstancesRequest) Validate() error {
	return dara.Validate(s)
}
