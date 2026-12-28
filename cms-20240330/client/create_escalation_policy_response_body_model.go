// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEscalationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateEscalationPolicyResponseBody
	GetRequestId() *string
	SetUuid(v string) *CreateEscalationPolicyResponseBody
	GetUuid() *string
}

type CreateEscalationPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 65bc0aeb-26e8-41c0-aaa2-a29ed69eb445
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The unique identifier of the newly created event escalation policy.
	//
	// example:
	//
	// a3726fb9a9a84c7ebf09c5a034d12e86
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s CreateEscalationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateEscalationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateEscalationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateEscalationPolicyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *CreateEscalationPolicyResponseBody) SetRequestId(v string) *CreateEscalationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateEscalationPolicyResponseBody) SetUuid(v string) *CreateEscalationPolicyResponseBody {
	s.Uuid = &v
	return s
}

func (s *CreateEscalationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
