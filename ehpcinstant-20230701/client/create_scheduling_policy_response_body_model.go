// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSchedulingPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateSchedulingPolicyResponseBody
	GetRequestId() *string
	SetSchedulingPolicyId(v string) *CreateSchedulingPolicyResponseBody
	GetSchedulingPolicyId() *string
}

type CreateSchedulingPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the scheduling policy.
	//
	// example:
	//
	// policy-xxxx
	SchedulingPolicyId *string `json:"SchedulingPolicyId,omitempty" xml:"SchedulingPolicyId,omitempty"`
}

func (s CreateSchedulingPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSchedulingPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSchedulingPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSchedulingPolicyResponseBody) GetSchedulingPolicyId() *string {
	return s.SchedulingPolicyId
}

func (s *CreateSchedulingPolicyResponseBody) SetRequestId(v string) *CreateSchedulingPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSchedulingPolicyResponseBody) SetSchedulingPolicyId(v string) *CreateSchedulingPolicyResponseBody {
	s.SchedulingPolicyId = &v
	return s
}

func (s *CreateSchedulingPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
