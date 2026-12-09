// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSchedulingPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllocationPolicy(v string) *UpdateSchedulingPolicyRequest
	GetAllocationPolicy() *string
	SetSchedulingPolicyId(v string) *UpdateSchedulingPolicyRequest
	GetSchedulingPolicyId() *string
	SetTimeOut(v int32) *UpdateSchedulingPolicyRequest
	GetTimeOut() *int32
}

type UpdateSchedulingPolicyRequest struct {
	// The inventory allocation policy.
	//
	// example:
	//
	// sequential
	AllocationPolicy *string `json:"AllocationPolicy,omitempty" xml:"AllocationPolicy,omitempty"`
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
	// The timeout period for job queuing, in minutes.
	//
	// example:
	//
	// 10
	TimeOut *int32 `json:"TimeOut,omitempty" xml:"TimeOut,omitempty"`
}

func (s UpdateSchedulingPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSchedulingPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateSchedulingPolicyRequest) GetAllocationPolicy() *string {
	return s.AllocationPolicy
}

func (s *UpdateSchedulingPolicyRequest) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *UpdateSchedulingPolicyRequest) GetTimeOut() *int32 {
	return s.TimeOut
}

func (s *UpdateSchedulingPolicyRequest) SetAllocationPolicy(v string) *UpdateSchedulingPolicyRequest {
	s.AllocationPolicy = &v
	return s
}

func (s *UpdateSchedulingPolicyRequest) SetSchedulingPolicyId(v string) *UpdateSchedulingPolicyRequest {
	s.SchedulingPolicyId = &v
	return s
}

func (s *UpdateSchedulingPolicyRequest) SetTimeOut(v int32) *UpdateSchedulingPolicyRequest {
	s.TimeOut = &v
	return s
}

func (s *UpdateSchedulingPolicyRequest) Validate() error {
	return dara.Validate(s)
}
