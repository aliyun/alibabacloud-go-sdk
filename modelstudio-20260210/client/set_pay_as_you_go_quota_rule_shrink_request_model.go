// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetPayAsYouGoQuotaRuleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccSubObjType(v string) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetAccSubObjType() *string
	SetAccSubObjValuesShrink(v string) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetAccSubObjValuesShrink() *string
	SetAlertStatus(v string) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetAlertStatus() *string
	SetAlertThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetAlertThresholdAmount() *float64
	SetStatus(v string) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetStatus() *string
	SetThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleShrinkRequest
	GetThresholdAmount() *float64
}

type SetPayAsYouGoQuotaRuleShrinkRequest struct {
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
	AccSubObjValuesShrink *string `json:"accSubObjValues,omitempty" xml:"accSubObjValues,omitempty"`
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

func (s SetPayAsYouGoQuotaRuleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetPayAsYouGoQuotaRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetAccSubObjType() *string {
	return s.AccSubObjType
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetAccSubObjValuesShrink() *string {
	return s.AccSubObjValuesShrink
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetAlertStatus() *string {
	return s.AlertStatus
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetAlertThresholdAmount() *float64 {
	return s.AlertThresholdAmount
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) GetThresholdAmount() *float64 {
	return s.ThresholdAmount
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetAccSubObjType(v string) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.AccSubObjType = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetAccSubObjValuesShrink(v string) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.AccSubObjValuesShrink = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetAlertStatus(v string) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.AlertStatus = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetAlertThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.AlertThresholdAmount = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetStatus(v string) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.Status = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) SetThresholdAmount(v float64) *SetPayAsYouGoQuotaRuleShrinkRequest {
	s.ThresholdAmount = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleShrinkRequest) Validate() error {
	return dara.Validate(s)
}
