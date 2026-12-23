// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSchedulingPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAllocationPolicy(v string) *DescribeSchedulingPolicyResponseBody
	GetAllocationPolicy() *string
	SetCreateTime(v string) *DescribeSchedulingPolicyResponseBody
	GetCreateTime() *string
	SetName(v string) *DescribeSchedulingPolicyResponseBody
	GetName() *string
	SetRequestId(v string) *DescribeSchedulingPolicyResponseBody
	GetRequestId() *string
	SetSchedulingPolicyId(v string) *DescribeSchedulingPolicyResponseBody
	GetSchedulingPolicyId() *string
	SetTimeOut(v int32) *DescribeSchedulingPolicyResponseBody
	GetTimeOut() *int32
}

type DescribeSchedulingPolicyResponseBody struct {
	// The inventory allocation policy.
	//
	// example:
	//
	// sequential
	AllocationPolicy *string `json:"AllocationPolicy,omitempty" xml:"AllocationPolicy,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-04-17 13:38:37
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The name of the scheduling policy.
	//
	// example:
	//
	// policy1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 04F0F334-1335-436C-A1D7-6C044FE73368
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
	// The job queue timeout period, in minutes.
	//
	// example:
	//
	// 10
	TimeOut *int32 `json:"TimeOut,omitempty" xml:"TimeOut,omitempty"`
}

func (s DescribeSchedulingPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSchedulingPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSchedulingPolicyResponseBody) GetAllocationPolicy() *string {
	return s.AllocationPolicy
}

func (s *DescribeSchedulingPolicyResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeSchedulingPolicyResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeSchedulingPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSchedulingPolicyResponseBody) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *DescribeSchedulingPolicyResponseBody) GetTimeOut() *int32 {
	return s.TimeOut
}

func (s *DescribeSchedulingPolicyResponseBody) SetAllocationPolicy(v string) *DescribeSchedulingPolicyResponseBody {
	s.AllocationPolicy = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) SetCreateTime(v string) *DescribeSchedulingPolicyResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) SetName(v string) *DescribeSchedulingPolicyResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) SetRequestId(v string) *DescribeSchedulingPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) SetSchedulingPolicyId(v string) *DescribeSchedulingPolicyResponseBody {
	s.SchedulingPolicyId = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) SetTimeOut(v int32) *DescribeSchedulingPolicyResponseBody {
	s.TimeOut = &v
	return s
}

func (s *DescribeSchedulingPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
