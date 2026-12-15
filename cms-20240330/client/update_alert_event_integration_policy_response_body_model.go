// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *UpdateAlertEventIntegrationPolicyResponseBody
	GetAlertEventIntegrationPolicyId() *string
	SetRequestId(v string) *UpdateAlertEventIntegrationPolicyResponseBody
	GetRequestId() *string
}

type UpdateAlertEventIntegrationPolicyResponseBody struct {
	// The ID of the integration.
	//
	// example:
	//
	// 123123123
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 111111-222-333-1111-33333
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *UpdateAlertEventIntegrationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicyId(v string) *UpdateAlertEventIntegrationPolicyResponseBody {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *UpdateAlertEventIntegrationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
