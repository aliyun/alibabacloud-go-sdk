// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIspFlushCacheInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *DescribeIspFlushCacheInstancesRequest
	GetDirection() *string
	SetIsp(v string) *DescribeIspFlushCacheInstancesRequest
	GetIsp() *string
	SetKeyword(v string) *DescribeIspFlushCacheInstancesRequest
	GetKeyword() *string
	SetLang(v string) *DescribeIspFlushCacheInstancesRequest
	GetLang() *string
	SetOrderBy(v string) *DescribeIspFlushCacheInstancesRequest
	GetOrderBy() *string
	SetPageNumber(v int32) *DescribeIspFlushCacheInstancesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeIspFlushCacheInstancesRequest
	GetPageSize() *int32
	SetType(v string) *DescribeIspFlushCacheInstancesRequest
	GetType() *string
}

type DescribeIspFlushCacheInstancesRequest struct {
	// The sort order. Valid values: ASC for ascending order and DESC for descending order.
	//
	// example:
	//
	// DESC
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The Internet service provider (ISP) to filter by. Valid values: TELECOM.
	//
	// example:
	//
	// TELECOM
	Isp *string `json:"Isp,omitempty" xml:"Isp,omitempty"`
	// The keyword used to query by instance ID or name.
	//
	// example:
	//
	// instance-123
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The language of the returned information. Valid values: zh for Chinese and en for English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The field used to sort the instance list. Valid values: EXPIRE_DATE.
	//
	// example:
	//
	// EXPIRE_DATE
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The number of the page to return. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The keyword type. Valid values: INSTANCE_ID for instance ID and INSTANCE_NAME for instance name.
	//
	// example:
	//
	// INSTANCE_ID
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeIspFlushCacheInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheInstancesRequest) GetDirection() *string {
	return s.Direction
}

func (s *DescribeIspFlushCacheInstancesRequest) GetIsp() *string {
	return s.Isp
}

func (s *DescribeIspFlushCacheInstancesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribeIspFlushCacheInstancesRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeIspFlushCacheInstancesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *DescribeIspFlushCacheInstancesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeIspFlushCacheInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeIspFlushCacheInstancesRequest) GetType() *string {
	return s.Type
}

func (s *DescribeIspFlushCacheInstancesRequest) SetDirection(v string) *DescribeIspFlushCacheInstancesRequest {
	s.Direction = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetIsp(v string) *DescribeIspFlushCacheInstancesRequest {
	s.Isp = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetKeyword(v string) *DescribeIspFlushCacheInstancesRequest {
	s.Keyword = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetLang(v string) *DescribeIspFlushCacheInstancesRequest {
	s.Lang = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetOrderBy(v string) *DescribeIspFlushCacheInstancesRequest {
	s.OrderBy = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetPageNumber(v int32) *DescribeIspFlushCacheInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetPageSize(v int32) *DescribeIspFlushCacheInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) SetType(v string) *DescribeIspFlushCacheInstancesRequest {
	s.Type = &v
	return s
}

func (s *DescribeIspFlushCacheInstancesRequest) Validate() error {
	return dara.Validate(s)
}
