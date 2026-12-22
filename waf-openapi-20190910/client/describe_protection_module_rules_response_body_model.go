// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeProtectionModuleRulesResponseBody
	GetRequestId() *string
	SetRules(v []*DescribeProtectionModuleRulesResponseBodyRules) *DescribeProtectionModuleRulesResponseBody
	GetRules() []*DescribeProtectionModuleRulesResponseBodyRules
	SetTotalCount(v int32) *DescribeProtectionModuleRulesResponseBody
	GetTotalCount() *int32
}

type DescribeProtectionModuleRulesResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The rule configuration information, including the rule ID, creation time, and status.
	Rules []*DescribeProtectionModuleRulesResponseBodyRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	// The total number of queried rule configurations.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeProtectionModuleRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleRulesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionModuleRulesResponseBody) GetRules() []*DescribeProtectionModuleRulesResponseBodyRules {
	return s.Rules
}

func (s *DescribeProtectionModuleRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeProtectionModuleRulesResponseBody) SetRequestId(v string) *DescribeProtectionModuleRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBody) SetRules(v []*DescribeProtectionModuleRulesResponseBodyRules) *DescribeProtectionModuleRulesResponseBody {
	s.Rules = v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBody) SetTotalCount(v int32) *DescribeProtectionModuleRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBody) Validate() error {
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

type DescribeProtectionModuleRulesResponseBodyRules struct {
	// The configuration content of the rule, which is converted into a JSON string constructed by a series of parameters.
	//
	// > The specific parameters involved vary based on the specified protection feature module configuration (**DefenseType**). For more information, see the specific description of the **Content*	- parameter.
	//
	// example:
	//
	// {"count":60,"interval":60,"ttl":300}
	Content map[string]interface{} `json:"Content,omitempty" xml:"Content,omitempty"`
	// The ID of the rule.
	//
	// example:
	//
	// 42755
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The status of the rule. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	Status *int64 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the rule was created. The value is a UNIX timestamp. Unit: seconds.
	//
	// example:
	//
	// 1570700044
	Time *int64 `json:"Time,omitempty" xml:"Time,omitempty"`
	// The version number of the current rule configuration.
	//
	// example:
	//
	// 2
	Version *int64 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeProtectionModuleRulesResponseBodyRules) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleRulesResponseBodyRules) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) GetContent() map[string]interface{} {
	return s.Content
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) GetRuleId() *int64 {
	return s.RuleId
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) GetStatus() *int64 {
	return s.Status
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) GetTime() *int64 {
	return s.Time
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) GetVersion() *int64 {
	return s.Version
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) SetContent(v map[string]interface{}) *DescribeProtectionModuleRulesResponseBodyRules {
	s.Content = v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) SetRuleId(v int64) *DescribeProtectionModuleRulesResponseBodyRules {
	s.RuleId = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) SetStatus(v int64) *DescribeProtectionModuleRulesResponseBodyRules {
	s.Status = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) SetTime(v int64) *DescribeProtectionModuleRulesResponseBodyRules {
	s.Time = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) SetVersion(v int64) *DescribeProtectionModuleRulesResponseBodyRules {
	s.Version = &v
	return s
}

func (s *DescribeProtectionModuleRulesResponseBodyRules) Validate() error {
	return dara.Validate(s)
}
