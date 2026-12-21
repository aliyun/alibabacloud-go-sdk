// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertEventIntegrationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *CreateAlertEventIntegrationPolicyResponseBody
	GetAlertEventIntegrationPolicyId() *string
	SetRequestId(v string) *CreateAlertEventIntegrationPolicyResponseBody
	GetRequestId() *string
}

type CreateAlertEventIntegrationPolicyResponseBody struct {
	// The returned ID string.
	//
	// example:
	//
	// 41ebd9ef8b614829bcb492af2c941a3f
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 123-123-234-345-123
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateAlertEventIntegrationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertEventIntegrationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *CreateAlertEventIntegrationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicyId(v string) *CreateAlertEventIntegrationPolicyResponseBody {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *CreateAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *CreateAlertEventIntegrationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAlertEventIntegrationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
