// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSchedulingPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllocationPolicy(v string) *CreateSchedulingPolicyRequest
	GetAllocationPolicy() *string
	SetName(v string) *CreateSchedulingPolicyRequest
	GetName() *string
	SetTimeOut(v int32) *CreateSchedulingPolicyRequest
	GetTimeOut() *int32
}

type CreateSchedulingPolicyRequest struct {
	// The inventory allocation policy.
	//
	// example:
	//
	// sequential
	AllocationPolicy *string `json:"AllocationPolicy,omitempty" xml:"AllocationPolicy,omitempty"`
	// The scheduling policy name.
	//
	// example:
	//
	// policy1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The timeout period for job queuing, in minutes.
	//
	// example:
	//
	// 10
	TimeOut *int32 `json:"TimeOut,omitempty" xml:"TimeOut,omitempty"`
}

func (s CreateSchedulingPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSchedulingPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateSchedulingPolicyRequest) GetAllocationPolicy() *string {
	return s.AllocationPolicy
}

func (s *CreateSchedulingPolicyRequest) GetName() *string {
	return s.Name
}

func (s *CreateSchedulingPolicyRequest) GetTimeOut() *int32 {
	return s.TimeOut
}

func (s *CreateSchedulingPolicyRequest) SetAllocationPolicy(v string) *CreateSchedulingPolicyRequest {
	s.AllocationPolicy = &v
	return s
}

func (s *CreateSchedulingPolicyRequest) SetName(v string) *CreateSchedulingPolicyRequest {
	s.Name = &v
	return s
}

func (s *CreateSchedulingPolicyRequest) SetTimeOut(v int32) *CreateSchedulingPolicyRequest {
	s.TimeOut = &v
	return s
}

func (s *CreateSchedulingPolicyRequest) Validate() error {
	return dara.Validate(s)
}
