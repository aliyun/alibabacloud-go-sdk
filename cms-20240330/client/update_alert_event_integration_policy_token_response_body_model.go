// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyTokenResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *UpdateAlertEventIntegrationPolicyTokenResponseBody
	GetAlertEventIntegrationPolicyId() *string
	SetRequestId(v string) *UpdateAlertEventIntegrationPolicyTokenResponseBody
	GetRequestId() *string
}

type UpdateAlertEventIntegrationPolicyTokenResponseBody struct {
	// The integration ID.
	//
	// example:
	//
	// 123123123123
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 264C3E89-XXXX-XXXX-XXXX-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyTokenResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyTokenResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponseBody) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponseBody) SetAlertEventIntegrationPolicyId(v string) *UpdateAlertEventIntegrationPolicyTokenResponseBody {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponseBody) SetRequestId(v string) *UpdateAlertEventIntegrationPolicyTokenResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponseBody) Validate() error {
	return dara.Validate(s)
}
