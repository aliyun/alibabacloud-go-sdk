// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRechargeGatewayQuotaRuleSubjectPackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAmount(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest
	GetAmount() *string
	SetClientToken(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest
	GetClientToken() *string
	SetRechargeContext(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest
	GetRechargeContext() *string
	SetRemark(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest
	GetRemark() *string
}

type RechargeGatewayQuotaRuleSubjectPackageRequest struct {
	// The number of credits added to the supplemental package. Use a string representing a positive decimal integer.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	Amount *string `json:"amount,omitempty" xml:"amount,omitempty"`
	// The idempotency token that is unique within the tenant. The token is case-sensitive, cannot be empty or contain only whitespace, and can be up to 128 UTF-8 bytes in length. Use a new token for different recharges. Retain the original token and parameters for timeout retries.
	//
	// This parameter is required.
	//
	// example:
	//
	// recharge-uuid-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The optional validation value for the recharge target. You can obtain this value by querying the usage details under the quota rule. If this value is provided, the system verifies whether the binding relationship and the associated quota period have changed. If they have changed, the recharge is rejected. If this value is not provided, the system performs the recharge based on the valid binding relationship and the current quota period at the time the request is first accepted. This parameter does not support empty strings or null values.
	//
	// example:
	//
	// opaque-window-context
	RechargeContext *string `json:"rechargeContext,omitempty" xml:"rechargeContext,omitempty"`
	// The remark for this recharge. The remark can be up to 100 characters in length.
	//
	// example:
	//
	// Temporarily increase test quota
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
}

func (s RechargeGatewayQuotaRuleSubjectPackageRequest) String() string {
	return dara.Prettify(s)
}

func (s RechargeGatewayQuotaRuleSubjectPackageRequest) GoString() string {
	return s.String()
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) GetAmount() *string {
	return s.Amount
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) GetRechargeContext() *string {
	return s.RechargeContext
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) GetRemark() *string {
	return s.Remark
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) SetAmount(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest {
	s.Amount = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) SetClientToken(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest {
	s.ClientToken = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) SetRechargeContext(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest {
	s.RechargeContext = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) SetRemark(v string) *RechargeGatewayQuotaRuleSubjectPackageRequest {
	s.Remark = &v
	return s
}

func (s *RechargeGatewayQuotaRuleSubjectPackageRequest) Validate() error {
	return dara.Validate(s)
}
