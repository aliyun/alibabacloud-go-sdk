// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNatRateLimitRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateNatRateLimitRuleResponseBody
	GetRequestId() *string
	SetRuleId(v string) *CreateNatRateLimitRuleResponseBody
	GetRuleId() *string
}

type CreateNatRateLimitRuleResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 2315DEB7-5E92-423A-91F7-4C1EC9AD****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the rate limiting rule.
	//
	// example:
	//
	// rule-****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s CreateNatRateLimitRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateNatRateLimitRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateNatRateLimitRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateNatRateLimitRuleResponseBody) GetRuleId() *string {
	return s.RuleId
}

func (s *CreateNatRateLimitRuleResponseBody) SetRequestId(v string) *CreateNatRateLimitRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateNatRateLimitRuleResponseBody) SetRuleId(v string) *CreateNatRateLimitRuleResponseBody {
	s.RuleId = &v
	return s
}

func (s *CreateNatRateLimitRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
