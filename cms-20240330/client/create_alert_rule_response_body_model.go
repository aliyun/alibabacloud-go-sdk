// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CreateAlertRuleResponseBody
	GetAlertRuleId() *string
	SetRequestId(v string) *CreateAlertRuleResponseBody
	GetRequestId() *string
}

type CreateAlertRuleResponseBody struct {
	// The unique ID of the newly created alert rule.
	//
	// example:
	//
	// a809e3c7-5db6-451a-80f8-bd0f07cf84a2
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 3430AE20-AFFF-597C-B553-2DF04B2933AA
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateAlertRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAlertRuleResponseBody) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CreateAlertRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAlertRuleResponseBody) SetAlertRuleId(v string) *CreateAlertRuleResponseBody {
	s.AlertRuleId = &v
	return s
}

func (s *CreateAlertRuleResponseBody) SetRequestId(v string) *CreateAlertRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAlertRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
