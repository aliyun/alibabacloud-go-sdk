// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertEventIntegrationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *DeleteAlertEventIntegrationPolicyResponseBody
	GetAlertEventIntegrationPolicyId() *string
	SetRequestId(v string) *DeleteAlertEventIntegrationPolicyResponseBody
	GetRequestId() *string
}

type DeleteAlertEventIntegrationPolicyResponseBody struct {
	// The ID of the integration.
	//
	// example:
	//
	// 11ebd9ef8b614829bcb492af2c941a3f
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 123-0F43-23423-AC43-34234
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteAlertEventIntegrationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertEventIntegrationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *DeleteAlertEventIntegrationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicyId(v string) *DeleteAlertEventIntegrationPolicyResponseBody {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *DeleteAlertEventIntegrationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
