// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainRuleGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeDomainRuleGroupResponseBody
	GetRequestId() *string
	SetRuleGroupId(v int64) *DescribeDomainRuleGroupResponseBody
	GetRuleGroupId() *int64
	SetWafAiStatus(v int32) *DescribeDomainRuleGroupResponseBody
	GetWafAiStatus() *int32
}

type DescribeDomainRuleGroupResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the protection rule group bound to the domain name. Valid values:
	//
	// - **1011**: the built-in strict rule group of WAF.
	//
	// - **1012**: the built-in medium rule group of WAF.
	//
	// - **1013**: the built-in loose rule group of WAF.
	//
	// Other values indicate the IDs of custom rule groups.
	//
	// example:
	//
	// 1012
	RuleGroupId *int64 `json:"RuleGroupId,omitempty" xml:"RuleGroupId,omitempty"`
	// The status of the intelligent rule hosting feature. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	WafAiStatus *int32 `json:"WafAiStatus,omitempty" xml:"WafAiStatus,omitempty"`
}

func (s DescribeDomainRuleGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainRuleGroupResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainRuleGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainRuleGroupResponseBody) GetRuleGroupId() *int64 {
	return s.RuleGroupId
}

func (s *DescribeDomainRuleGroupResponseBody) GetWafAiStatus() *int32 {
	return s.WafAiStatus
}

func (s *DescribeDomainRuleGroupResponseBody) SetRequestId(v string) *DescribeDomainRuleGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainRuleGroupResponseBody) SetRuleGroupId(v int64) *DescribeDomainRuleGroupResponseBody {
	s.RuleGroupId = &v
	return s
}

func (s *DescribeDomainRuleGroupResponseBody) SetWafAiStatus(v int32) *DescribeDomainRuleGroupResponseBody {
	s.WafAiStatus = &v
	return s
}

func (s *DescribeDomainRuleGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
