// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetPayAsYouGoQuotaRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccSubObjType(v string) *SetPayAsYouGoQuotaRuleRequest
	GetAccSubObjType() *string
	SetAccSubObjValues(v []*string) *SetPayAsYouGoQuotaRuleRequest
	GetAccSubObjValues() []*string
	SetAlertStatus(v string) *SetPayAsYouGoQuotaRuleRequest
	GetAlertStatus() *string
	SetAlertThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleRequest
	GetAlertThresholdAmount() *float64
	SetStatus(v string) *SetPayAsYouGoQuotaRuleRequest
	GetStatus() *string
	SetThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleRequest
	GetThresholdAmount() *float64
}

type SetPayAsYouGoQuotaRuleRequest struct {
	// The budget object type. Valid values:
	//
	// - uid
	//
	// - workSpaceId
	//
	// - apiKeyId
	//
	// This parameter is required.
	//
	// example:
	//
	// workSpaceId
	AccSubObjType *string `json:"accSubObjType,omitempty" xml:"accSubObjType,omitempty"`
	// The list of budget objects.
	//
	// - If accSubObjType is set to uid, specify the UID of the Alibaba Cloud account that initiates the request.
	//
	// - If accSubObjType is set to workSpaceId, specify the workspace ID.
	//
	// - If accSubObjType is set to apiKeyId, specify the API key ID.
	//
	// example:
	//
	// ["ws-123abc"]
	AccSubObjValues []*string `json:"accSubObjValues,omitempty" xml:"accSubObjValues,omitempty" type:"Repeated"`
	// The status of the alert rule. Valid values:
	//
	// - active: Valid.
	//
	// - disabled: Disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// active
	AlertStatus *string `json:"alertStatus,omitempty" xml:"alertStatus,omitempty"`
	// The budget alert threshold. Specify a percentage value. For example, to set the alert threshold to 80%, enter 80.
	//
	// This parameter is required.
	//
	// example:
	//
	// 80
	AlertThresholdAmount *float64 `json:"alertThresholdAmount,omitempty" xml:"alertThresholdAmount,omitempty"`
	// Specifies whether to immediately stop services when the budget is reached. Valid values:
	//
	// - active: Enabled.
	//
	// - disabled: Disabled.
	//
	// 	Notice: If AlertStatus is set to disabled, the server forcibly sets this parameter to disabled. If alerting is disabled, the start and stop feature is also disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The upper limit threshold of the budget. Unit: CNY or USD, depending on the currency of the customer.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1000
	ThresholdAmount *float64 `json:"thresholdAmount,omitempty" xml:"thresholdAmount,omitempty"`
}

func (s SetPayAsYouGoQuotaRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s SetPayAsYouGoQuotaRuleRequest) GoString() string {
	return s.String()
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetAccSubObjType() *string {
	return s.AccSubObjType
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetAccSubObjValues() []*string {
	return s.AccSubObjValues
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetAlertStatus() *string {
	return s.AlertStatus
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetAlertThresholdAmount() *float64 {
	return s.AlertThresholdAmount
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetStatus() *string {
	return s.Status
}

func (s *SetPayAsYouGoQuotaRuleRequest) GetThresholdAmount() *float64 {
	return s.ThresholdAmount
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetAccSubObjType(v string) *SetPayAsYouGoQuotaRuleRequest {
	s.AccSubObjType = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetAccSubObjValues(v []*string) *SetPayAsYouGoQuotaRuleRequest {
	s.AccSubObjValues = v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetAlertStatus(v string) *SetPayAsYouGoQuotaRuleRequest {
	s.AlertStatus = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetAlertThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleRequest {
	s.AlertThresholdAmount = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetStatus(v string) *SetPayAsYouGoQuotaRuleRequest {
	s.Status = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) SetThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleRequest {
	s.ThresholdAmount = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleRequest) Validate() error {
	return dara.Validate(s)
}
