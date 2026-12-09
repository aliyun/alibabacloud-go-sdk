// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSchedulingPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchedulingPolicyId(v string) *DescribeSchedulingPolicyRequest
	GetSchedulingPolicyId() *string
}

type DescribeSchedulingPolicyRequest struct {
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
}

func (s DescribeSchedulingPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSchedulingPolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeSchedulingPolicyRequest) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *DescribeSchedulingPolicyRequest) SetSchedulingPolicyId(v string) *DescribeSchedulingPolicyRequest {
	s.SchedulingPolicyId = &v
	return s
}

func (s *DescribeSchedulingPolicyRequest) Validate() error {
	return dara.Validate(s)
}
