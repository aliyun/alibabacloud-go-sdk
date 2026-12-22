// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIsSubscribe(v int64) *DescribeRulesResponseBody
	GetIsSubscribe() *int64
	SetRequestId(v string) *DescribeRulesResponseBody
	GetRequestId() *string
	SetRuleGroupName(v string) *DescribeRulesResponseBody
	GetRuleGroupName() *string
	SetRuleGroupTemplateId(v string) *DescribeRulesResponseBody
	GetRuleGroupTemplateId() *string
	SetRuleGroupTemplateName(v string) *DescribeRulesResponseBody
	GetRuleGroupTemplateName() *string
	SetRules(v []*DescribeRulesResponseBodyRules) *DescribeRulesResponseBody
	GetRules() []*DescribeRulesResponseBodyRules
	SetTotalCount(v int32) *DescribeRulesResponseBody
	GetTotalCount() *int32
}

type DescribeRulesResponseBody struct {
	// The automatic update status of the rule group. Valid values:
	//
	// - 1: automatic update
	//
	// - 2: no automatic update
	//
	// example:
	//
	// 1
	IsSubscribe *int64 `json:"IsSubscribe,omitempty" xml:"IsSubscribe,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-*
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The name of the regular expression rule group.
	//
	// example:
	//
	// test111
	RuleGroupName *string `json:"RuleGroupName,omitempty" xml:"RuleGroupName,omitempty"`
	// The ID of the regular expression rule group.
	//
	// example:
	//
	// 1012
	RuleGroupTemplateId *string `json:"RuleGroupTemplateId,omitempty" xml:"RuleGroupTemplateId,omitempty"`
	// The name of the rule group.
	//
	// example:
	//
	// rule_group_test
	RuleGroupTemplateName *string `json:"RuleGroupTemplateName,omitempty" xml:"RuleGroupTemplateName,omitempty"`
	// The list of rules.
	Rules []*DescribeRulesResponseBodyRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	// The total number of rules returned.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRulesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRulesResponseBody) GetIsSubscribe() *int64 {
	return s.IsSubscribe
}

func (s *DescribeRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRulesResponseBody) GetRuleGroupName() *string {
	return s.RuleGroupName
}

func (s *DescribeRulesResponseBody) GetRuleGroupTemplateId() *string {
	return s.RuleGroupTemplateId
}

func (s *DescribeRulesResponseBody) GetRuleGroupTemplateName() *string {
	return s.RuleGroupTemplateName
}

func (s *DescribeRulesResponseBody) GetRules() []*DescribeRulesResponseBodyRules {
	return s.Rules
}

func (s *DescribeRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeRulesResponseBody) SetIsSubscribe(v int64) *DescribeRulesResponseBody {
	s.IsSubscribe = &v
	return s
}

func (s *DescribeRulesResponseBody) SetRequestId(v string) *DescribeRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRulesResponseBody) SetRuleGroupName(v string) *DescribeRulesResponseBody {
	s.RuleGroupName = &v
	return s
}

func (s *DescribeRulesResponseBody) SetRuleGroupTemplateId(v string) *DescribeRulesResponseBody {
	s.RuleGroupTemplateId = &v
	return s
}

func (s *DescribeRulesResponseBody) SetRuleGroupTemplateName(v string) *DescribeRulesResponseBody {
	s.RuleGroupTemplateName = &v
	return s
}

func (s *DescribeRulesResponseBody) SetRules(v []*DescribeRulesResponseBodyRules) *DescribeRulesResponseBody {
	s.Rules = v
	return s
}

func (s *DescribeRulesResponseBody) SetTotalCount(v int32) *DescribeRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeRulesResponseBody) Validate() error {
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRulesResponseBodyRules struct {
	// The application type. Valid values:
	//
	// -  **0**: general
	//
	// -  **1**: WordPress
	//
	// -  **2**: DedeCMS
	//
	// -  **3**: Discuz
	//
	// -  **4**: phpCMS
	//
	// -  **5**: ECShop
	//
	// -  **6**: ShopEx
	//
	// -  **7**: Drupal
	//
	// -  **8**: Joomla
	//
	// -  **9**: MetInfo
	//
	// -  **10**: Struts2
	//
	// -  **11**: SpringBoot
	//
	// -  **12**: JBoss
	//
	// -  **13**: WebLogic
	//
	// -  **14**: WebSphere
	//
	// -  **15**: Tomcat
	//
	// -  **16**: ES
	//
	// -  **17**: ThinkPHP
	//
	// -  **18**: Fastjson
	//
	// -  **19**: ImageMagick
	//
	// -  **20**: PHPWind
	//
	// -  **21**: PHPAdmin
	//
	// -  **99**: other
	//
	// example:
	//
	// 15
	ApplicationType *int32 `json:"ApplicationType,omitempty" xml:"ApplicationType,omitempty"`
	// The CVE ID.
	//
	// example:
	//
	// CVE-2021-*
	CveId *string `json:"CveId,omitempty" xml:"CveId,omitempty"`
	// The CVE link.
	//
	// example:
	//
	// https://avd.aliyun.com/
	CveUrl *string `json:"CveUrl,omitempty" xml:"CveUrl,omitempty"`
	// The description of the rule.
	//
	// example:
	//
	// Default
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The protection type. Valid values:
	//
	// -  **11**: SQL injection
	//
	// -  **12**: cross-site scripting (XSS)
	//
	// -  **13**: code execute
	//
	// -  **14**: CRLF
	//
	// -  **15**: local file inclusion (LFI)
	//
	// -  **16**: remote file inclusion (RFI)
	//
	// -  **17**: webshell
	//
	// -  **19**: cross-site request forgery
	//
	// -  **20**: other
	//
	// -  **21**: SEMA
	//
	// example:
	//
	// 11
	ProtectionType *int32 `json:"ProtectionType,omitempty" xml:"ProtectionType,omitempty"`
	// The risk level of the rule. Valid values:
	//
	// - **0**: high risk
	//
	// - **1**: medium risk
	//
	// - **2**: low risk
	//
	// example:
	//
	// 0
	RiskLevel *int32 `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The ID of the rule.
	//
	// example:
	//
	// 42755
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// rules_41
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The time when the rule was updated.
	//
	// example:
	//
	// 1684120148.0
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s DescribeRulesResponseBodyRules) String() string {
	return dara.Prettify(s)
}

func (s DescribeRulesResponseBodyRules) GoString() string {
	return s.String()
}

func (s *DescribeRulesResponseBodyRules) GetApplicationType() *int32 {
	return s.ApplicationType
}

func (s *DescribeRulesResponseBodyRules) GetCveId() *string {
	return s.CveId
}

func (s *DescribeRulesResponseBodyRules) GetCveUrl() *string {
	return s.CveUrl
}

func (s *DescribeRulesResponseBodyRules) GetDescription() *string {
	return s.Description
}

func (s *DescribeRulesResponseBodyRules) GetProtectionType() *int32 {
	return s.ProtectionType
}

func (s *DescribeRulesResponseBodyRules) GetRiskLevel() *int32 {
	return s.RiskLevel
}

func (s *DescribeRulesResponseBodyRules) GetRuleId() *int64 {
	return s.RuleId
}

func (s *DescribeRulesResponseBodyRules) GetRuleName() *string {
	return s.RuleName
}

func (s *DescribeRulesResponseBodyRules) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *DescribeRulesResponseBodyRules) SetApplicationType(v int32) *DescribeRulesResponseBodyRules {
	s.ApplicationType = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetCveId(v string) *DescribeRulesResponseBodyRules {
	s.CveId = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetCveUrl(v string) *DescribeRulesResponseBodyRules {
	s.CveUrl = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetDescription(v string) *DescribeRulesResponseBodyRules {
	s.Description = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetProtectionType(v int32) *DescribeRulesResponseBodyRules {
	s.ProtectionType = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetRiskLevel(v int32) *DescribeRulesResponseBodyRules {
	s.RiskLevel = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetRuleId(v int64) *DescribeRulesResponseBodyRules {
	s.RuleId = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetRuleName(v string) *DescribeRulesResponseBodyRules {
	s.RuleName = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) SetUpdateTime(v int64) *DescribeRulesResponseBodyRules {
	s.UpdateTime = &v
	return s
}

func (s *DescribeRulesResponseBodyRules) Validate() error {
	return dara.Validate(s)
}
