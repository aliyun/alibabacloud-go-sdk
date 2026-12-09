// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSchedulingPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateSchedulingPolicyResponseBody
	GetRequestId() *string
}

type UpdateSchedulingPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateSchedulingPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSchedulingPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSchedulingPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSchedulingPolicyResponseBody) SetRequestId(v string) *UpdateSchedulingPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSchedulingPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
