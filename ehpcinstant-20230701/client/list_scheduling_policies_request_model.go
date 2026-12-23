// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSchedulingPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListSchedulingPoliciesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSchedulingPoliciesRequest
	GetPageSize() *int32
}

type ListSchedulingPoliciesRequest struct {
	// The page number for a paging query.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page in a paging query. Maximum value: 100. Default value: 10.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListSchedulingPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSchedulingPoliciesRequest) GoString() string {
	return s.String()
}

func (s *ListSchedulingPoliciesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSchedulingPoliciesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSchedulingPoliciesRequest) SetPageNumber(v int32) *ListSchedulingPoliciesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSchedulingPoliciesRequest) SetPageSize(v int32) *ListSchedulingPoliciesRequest {
	s.PageSize = &v
	return s
}

func (s *ListSchedulingPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
