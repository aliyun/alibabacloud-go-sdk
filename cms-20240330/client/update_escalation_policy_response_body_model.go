// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEscalationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateEscalationPolicyResponseBody
	GetRequestId() *string
	SetUuid(v string) *UpdateEscalationPolicyResponseBody
	GetUuid() *string
}

type UpdateEscalationPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 4D7A5C31-8E26-4B60-9F35-0AC172BD4E98
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the updated incident escalation policy. The value is the same as the `uuid` in the request path.
	//
	// example:
	//
	// 7db18a2c4e59473ea15c9b678203df40
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s UpdateEscalationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateEscalationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateEscalationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateEscalationPolicyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *UpdateEscalationPolicyResponseBody) SetRequestId(v string) *UpdateEscalationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateEscalationPolicyResponseBody) SetUuid(v string) *UpdateEscalationPolicyResponseBody {
	s.Uuid = &v
	return s
}

func (s *UpdateEscalationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
