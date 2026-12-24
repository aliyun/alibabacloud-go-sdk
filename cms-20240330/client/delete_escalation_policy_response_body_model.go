// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEscalationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteEscalationPolicyResponseBody
	GetRequestId() *string
	SetUuid(v string) *DeleteEscalationPolicyResponseBody
	GetUuid() *string
}

type DeleteEscalationPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 6D9E4B18-C2A7-41F0-88B5-4E3D6CC1A280
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the deleted escalation policy, which is the same as the `uuid` in the request.
	//
	// example:
	//
	// e317cd2170444fb187523ae50a9a690c
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s DeleteEscalationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteEscalationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteEscalationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteEscalationPolicyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteEscalationPolicyResponseBody) SetRequestId(v string) *DeleteEscalationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteEscalationPolicyResponseBody) SetUuid(v string) *DeleteEscalationPolicyResponseBody {
	s.Uuid = &v
	return s
}

func (s *DeleteEscalationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
