// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableEscalationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableEscalationPolicyResponseBody
	GetRequestId() *string
	SetUuid(v string) *DisableEscalationPolicyResponseBody
	GetUuid() *string
}

type DisableEscalationPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 01A2BC34-56DE-4789-ABCD-EF0123456789
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the successfully disabled upgrade policy, which is the same as the `uuid` in the request path.
	//
	// example:
	//
	// 7c4f2a19b6e84d50a3f18c2790d5e6ba
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s DisableEscalationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableEscalationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DisableEscalationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableEscalationPolicyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *DisableEscalationPolicyResponseBody) SetRequestId(v string) *DisableEscalationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableEscalationPolicyResponseBody) SetUuid(v string) *DisableEscalationPolicyResponseBody {
	s.Uuid = &v
	return s
}

func (s *DisableEscalationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
