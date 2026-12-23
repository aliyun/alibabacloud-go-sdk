// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFirewallPoliciesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterShrink(v string) *ListFirewallPoliciesShrinkRequest
	GetFilterShrink() *string
	SetPageNumber(v int32) *ListFirewallPoliciesShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListFirewallPoliciesShrinkRequest
	GetPageSize() *int32
}

type ListFirewallPoliciesShrinkRequest struct {
	// The filter conditions for the query.
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paging query. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListFirewallPoliciesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *ListFirewallPoliciesShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListFirewallPoliciesShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFirewallPoliciesShrinkRequest) SetFilterShrink(v string) *ListFirewallPoliciesShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *ListFirewallPoliciesShrinkRequest) SetPageNumber(v int32) *ListFirewallPoliciesShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListFirewallPoliciesShrinkRequest) SetPageSize(v int32) *ListFirewallPoliciesShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListFirewallPoliciesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
