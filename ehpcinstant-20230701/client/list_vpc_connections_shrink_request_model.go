// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcConnectionsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterShrink(v string) *ListVpcConnectionsShrinkRequest
	GetFilterShrink() *string
	SetPageNumber(v int32) *ListVpcConnectionsShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVpcConnectionsShrinkRequest
	GetPageSize() *int32
}

type ListVpcConnectionsShrinkRequest struct {
	// The filter conditions for the query.
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page for a paging query. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListVpcConnectionsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *ListVpcConnectionsShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVpcConnectionsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVpcConnectionsShrinkRequest) SetFilterShrink(v string) *ListVpcConnectionsShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *ListVpcConnectionsShrinkRequest) SetPageNumber(v int32) *ListVpcConnectionsShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListVpcConnectionsShrinkRequest) SetPageSize(v int32) *ListVpcConnectionsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListVpcConnectionsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
