// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSchedulingPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListSchedulingPoliciesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSchedulingPoliciesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListSchedulingPoliciesResponseBody
	GetRequestId() *string
	SetSchedulingPolicies(v []*ListSchedulingPoliciesResponseBodySchedulingPolicies) *ListSchedulingPoliciesResponseBody
	GetSchedulingPolicies() []*ListSchedulingPoliciesResponseBodySchedulingPolicies
	SetTotalCount(v int32) *ListSchedulingPoliciesResponseBody
	GetTotalCount() *int32
}

type ListSchedulingPoliciesResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 04F0F334-1335-436C-A1D7-6C044FE7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of scheduling policies.
	SchedulingPolicies []*ListSchedulingPoliciesResponseBodySchedulingPolicies `json:"SchedulingPolicies,omitempty" xml:"SchedulingPolicies,omitempty" type:"Repeated"`
	// The total number of entries that meet the request conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 40
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListSchedulingPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSchedulingPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSchedulingPoliciesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSchedulingPoliciesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSchedulingPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSchedulingPoliciesResponseBody) GetSchedulingPolicies() []*ListSchedulingPoliciesResponseBodySchedulingPolicies {
	return s.SchedulingPolicies
}

func (s *ListSchedulingPoliciesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSchedulingPoliciesResponseBody) SetPageNumber(v int32) *ListSchedulingPoliciesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBody) SetPageSize(v int32) *ListSchedulingPoliciesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBody) SetRequestId(v string) *ListSchedulingPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBody) SetSchedulingPolicies(v []*ListSchedulingPoliciesResponseBodySchedulingPolicies) *ListSchedulingPoliciesResponseBody {
	s.SchedulingPolicies = v
	return s
}

func (s *ListSchedulingPoliciesResponseBody) SetTotalCount(v int32) *ListSchedulingPoliciesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBody) Validate() error {
	if s.SchedulingPolicies != nil {
		for _, item := range s.SchedulingPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSchedulingPoliciesResponseBodySchedulingPolicies struct {
	// The creation time.
	//
	// example:
	//
	// 2026-06-03 18:27:16
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The name of the scheduling policy.
	//
	// example:
	//
	// policy1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
}

func (s ListSchedulingPoliciesResponseBodySchedulingPolicies) String() string {
	return dara.Prettify(s)
}

func (s ListSchedulingPoliciesResponseBodySchedulingPolicies) GoString() string {
	return s.String()
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) GetName() *string {
	return s.Name
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) SetCreateTime(v string) *ListSchedulingPoliciesResponseBodySchedulingPolicies {
	s.CreateTime = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) SetName(v string) *ListSchedulingPoliciesResponseBodySchedulingPolicies {
	s.Name = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) SetSchedulingPolicyId(v string) *ListSchedulingPoliciesResponseBodySchedulingPolicies {
	s.SchedulingPolicyId = &v
	return s
}

func (s *ListSchedulingPoliciesResponseBodySchedulingPolicies) Validate() error {
	return dara.Validate(s)
}
