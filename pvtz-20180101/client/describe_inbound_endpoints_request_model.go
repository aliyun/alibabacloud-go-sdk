// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeInboundEndpointsRequest
	GetLang() *string
	SetPageNumber(v int32) *DescribeInboundEndpointsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeInboundEndpointsRequest
	GetPageSize() *int32
}

type DescribeInboundEndpointsRequest struct {
	// The language.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging Settings for the number of entries per page in a paged query. Maximum value: **100**. Default value: **20**.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s DescribeInboundEndpointsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsRequest) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeInboundEndpointsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeInboundEndpointsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeInboundEndpointsRequest) SetLang(v string) *DescribeInboundEndpointsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeInboundEndpointsRequest) SetPageNumber(v int32) *DescribeInboundEndpointsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeInboundEndpointsRequest) SetPageSize(v int32) *DescribeInboundEndpointsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeInboundEndpointsRequest) Validate() error {
	return dara.Validate(s)
}
