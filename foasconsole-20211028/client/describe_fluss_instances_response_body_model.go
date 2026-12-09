// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFlussInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstances(v []*FlussInstance) *DescribeFlussInstancesResponseBody
	GetInstances() []*FlussInstance
	SetPageIndex(v int32) *DescribeFlussInstancesResponseBody
	GetPageIndex() *int32
	SetPageSize(v int32) *DescribeFlussInstancesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeFlussInstancesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeFlussInstancesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeFlussInstancesResponseBody
	GetTotalCount() *int32
	SetTotalPage(v int32) *DescribeFlussInstancesResponseBody
	GetTotalPage() *int32
}

type DescribeFlussInstancesResponseBody struct {
	// The list of Fluss instances returned in this query.
	Instances []*FlussInstance `json:"Instances,omitempty" xml:"Instances,omitempty" type:"Repeated"`
	// The page number returned in this query.
	//
	// example:
	//
	// 1
	PageIndex *int32 `json:"PageIndex,omitempty" xml:"PageIndex,omitempty"`
	// The maximum number of records returned in this request.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 67F33190-946B-1105-B6A1-E2DF0426DD51
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the query was successful. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of data records that meet the request conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 15
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total number of pages that meet the query conditions.
	//
	// example:
	//
	// 2
	TotalPage *int32 `json:"TotalPage,omitempty" xml:"TotalPage,omitempty"`
}

func (s DescribeFlussInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeFlussInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeFlussInstancesResponseBody) GetInstances() []*FlussInstance {
	return s.Instances
}

func (s *DescribeFlussInstancesResponseBody) GetPageIndex() *int32 {
	return s.PageIndex
}

func (s *DescribeFlussInstancesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeFlussInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeFlussInstancesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeFlussInstancesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeFlussInstancesResponseBody) GetTotalPage() *int32 {
	return s.TotalPage
}

func (s *DescribeFlussInstancesResponseBody) SetInstances(v []*FlussInstance) *DescribeFlussInstancesResponseBody {
	s.Instances = v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetPageIndex(v int32) *DescribeFlussInstancesResponseBody {
	s.PageIndex = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetPageSize(v int32) *DescribeFlussInstancesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetRequestId(v string) *DescribeFlussInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetSuccess(v bool) *DescribeFlussInstancesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetTotalCount(v int32) *DescribeFlussInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) SetTotalPage(v int32) *DescribeFlussInstancesResponseBody {
	s.TotalPage = &v
	return s
}

func (s *DescribeFlussInstancesResponseBody) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
