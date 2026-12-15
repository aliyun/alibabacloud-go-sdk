// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertEventIntegrationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *DisableAlertEventIntegrationPolicyResponseBody
	GetAlertEventIntegrationPolicyId() *string
	SetRequestId(v string) *DisableAlertEventIntegrationPolicyResponseBody
	GetRequestId() *string
}

type DisableAlertEventIntegrationPolicyResponseBody struct {
	// The ID of the paused integration.
	//
	// example:
	//
	// 11ebd9ef8b614829bcb492af2c941a3f
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 123-123-234-345-123
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DisableAlertEventIntegrationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertEventIntegrationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DisableAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *DisableAlertEventIntegrationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicyId(v string) *DisableAlertEventIntegrationPolicyResponseBody {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *DisableAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *DisableAlertEventIntegrationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableAlertEventIntegrationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
