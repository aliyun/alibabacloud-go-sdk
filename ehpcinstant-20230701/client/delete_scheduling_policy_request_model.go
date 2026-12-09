// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSchedulingPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchedulingPolicyId(v string) *DeleteSchedulingPolicyRequest
	GetSchedulingPolicyId() *string
}

type DeleteSchedulingPolicyRequest struct {
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
}

func (s DeleteSchedulingPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSchedulingPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteSchedulingPolicyRequest) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *DeleteSchedulingPolicyRequest) SetSchedulingPolicyId(v string) *DeleteSchedulingPolicyRequest {
	s.SchedulingPolicyId = &v
	return s
}

func (s *DeleteSchedulingPolicyRequest) Validate() error {
	return dara.Validate(s)
}
