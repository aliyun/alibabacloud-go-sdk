// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEscalationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEscalationPolicy(v *IncidentEscalationPolicyForView) *GetEscalationPolicyResponseBody
	GetEscalationPolicy() *IncidentEscalationPolicyForView
	SetRequestId(v string) *GetEscalationPolicyResponseBody
	GetRequestId() *string
}

type GetEscalationPolicyResponseBody struct {
	EscalationPolicy *IncidentEscalationPolicyForView `json:"escalationPolicy,omitempty" xml:"escalationPolicy,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A1D000-2A3B-1C4D-8E5F-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetEscalationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEscalationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *GetEscalationPolicyResponseBody) GetEscalationPolicy() *IncidentEscalationPolicyForView {
	return s.EscalationPolicy
}

func (s *GetEscalationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEscalationPolicyResponseBody) SetEscalationPolicy(v *IncidentEscalationPolicyForView) *GetEscalationPolicyResponseBody {
	s.EscalationPolicy = v
	return s
}

func (s *GetEscalationPolicyResponseBody) SetRequestId(v string) *GetEscalationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEscalationPolicyResponseBody) Validate() error {
	if s.EscalationPolicy != nil {
		if err := s.EscalationPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
