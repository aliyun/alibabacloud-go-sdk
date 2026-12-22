// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRuleGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeRuleGroupsResponseBody
	GetRequestId() *string
	SetRuleGroups(v []*DescribeRuleGroupsResponseBodyRuleGroups) *DescribeRuleGroupsResponseBody
	GetRuleGroups() []*DescribeRuleGroupsResponseBodyRuleGroups
	SetTaskStatus(v int32) *DescribeRuleGroupsResponseBody
	GetTaskStatus() *int32
	SetTotal(v int32) *DescribeRuleGroupsResponseBody
	GetTotal() *int32
	SetWafTaskId(v string) *DescribeRuleGroupsResponseBody
	GetWafTaskId() *string
}

type DescribeRuleGroupsResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 02E9A4B8-90FB-5F41-A049-*
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of rule groups.
	RuleGroups []*DescribeRuleGroupsResponseBodyRuleGroups `json:"RuleGroups,omitempty" xml:"RuleGroups,omitempty" type:"Repeated"`
	// The execution status of the current request. Valid values:
	//
	// - **0**: The task is waiting to be executed.
	//
	// - **1**: The task is being executed.
	//
	// - **2**: The task is completed.
	//
	// example:
	//
	// 2
	TaskStatus *int32 `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The total number of returned entries.
	//
	// example:
	//
	// 1
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
	// The ID of the WAF request.
	//
	// example:
	//
	// 123
	WafTaskId *string `json:"WafTaskId,omitempty" xml:"WafTaskId,omitempty"`
}

func (s DescribeRuleGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRuleGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRuleGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRuleGroupsResponseBody) GetRuleGroups() []*DescribeRuleGroupsResponseBodyRuleGroups {
	return s.RuleGroups
}

func (s *DescribeRuleGroupsResponseBody) GetTaskStatus() *int32 {
	return s.TaskStatus
}

func (s *DescribeRuleGroupsResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *DescribeRuleGroupsResponseBody) GetWafTaskId() *string {
	return s.WafTaskId
}

func (s *DescribeRuleGroupsResponseBody) SetRequestId(v string) *DescribeRuleGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRuleGroupsResponseBody) SetRuleGroups(v []*DescribeRuleGroupsResponseBodyRuleGroups) *DescribeRuleGroupsResponseBody {
	s.RuleGroups = v
	return s
}

func (s *DescribeRuleGroupsResponseBody) SetTaskStatus(v int32) *DescribeRuleGroupsResponseBody {
	s.TaskStatus = &v
	return s
}

func (s *DescribeRuleGroupsResponseBody) SetTotal(v int32) *DescribeRuleGroupsResponseBody {
	s.Total = &v
	return s
}

func (s *DescribeRuleGroupsResponseBody) SetWafTaskId(v string) *DescribeRuleGroupsResponseBody {
	s.WafTaskId = &v
	return s
}

func (s *DescribeRuleGroupsResponseBody) Validate() error {
	if s.RuleGroups != nil {
		for _, item := range s.RuleGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRuleGroupsResponseBodyRuleGroups struct {
	// The description of the rule group.
	//
	// example:
	//
	// desc
	Desc *string `json:"Desc,omitempty" xml:"Desc,omitempty"`
	// The list of domain names that reference the current rule group.
	DomainList []*string `json:"DomainList,omitempty" xml:"DomainList,omitempty" type:"Repeated"`
	// The name of the rule group.
	//
	// example:
	//
	// rule_group_test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the rule group.
	//
	// example:
	//
	// 116562
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The number of rules in the rule group.
	//
	// example:
	//
	// 1
	RuleCnt *int32 `json:"RuleCnt,omitempty" xml:"RuleCnt,omitempty"`
	// The name of the rule template.
	//
	// example:
	//
	// rule_group_test
	RuleGroupTemplateName *string `json:"RuleGroupTemplateName,omitempty" xml:"RuleGroupTemplateName,omitempty"`
	// The time when the rule group was updated. The value is a UNIX timestamp accurate to seconds.
	//
	// example:
	//
	// 1711445265
	RuleGroupUpdateTime *int64 `json:"RuleGroupUpdateTime,omitempty" xml:"RuleGroupUpdateTime,omitempty"`
	// The rule group template.
	//
	// example:
	//
	// 1102
	TemplatePolicyId *int64 `json:"TemplatePolicyId,omitempty" xml:"TemplatePolicyId,omitempty"`
	// The type of the rule group. Valid values:
	//
	// - **10**: system rule group
	//
	// - **1**: custom rule group
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
	// The version number of the current configuration. This parameter is used to implement optimistic locking.
	//
	// example:
	//
	// 11
	WafVersion *int64 `json:"WafVersion,omitempty" xml:"WafVersion,omitempty"`
}

func (s DescribeRuleGroupsResponseBodyRuleGroups) String() string {
	return dara.Prettify(s)
}

func (s DescribeRuleGroupsResponseBodyRuleGroups) GoString() string {
	return s.String()
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetDesc() *string {
	return s.Desc
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetDomainList() []*string {
	return s.DomainList
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetName() *string {
	return s.Name
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetRuleCnt() *int32 {
	return s.RuleCnt
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetRuleGroupTemplateName() *string {
	return s.RuleGroupTemplateName
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetRuleGroupUpdateTime() *int64 {
	return s.RuleGroupUpdateTime
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetTemplatePolicyId() *int64 {
	return s.TemplatePolicyId
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetType() *int32 {
	return s.Type
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) GetWafVersion() *int64 {
	return s.WafVersion
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetDesc(v string) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.Desc = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetDomainList(v []*string) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.DomainList = v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetName(v string) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.Name = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetPolicyId(v int64) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.PolicyId = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetRuleCnt(v int32) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.RuleCnt = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetRuleGroupTemplateName(v string) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.RuleGroupTemplateName = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetRuleGroupUpdateTime(v int64) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.RuleGroupUpdateTime = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetTemplatePolicyId(v int64) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.TemplatePolicyId = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetType(v int32) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.Type = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) SetWafVersion(v int64) *DescribeRuleGroupsResponseBodyRuleGroups {
	s.WafVersion = &v
	return s
}

func (s *DescribeRuleGroupsResponseBodyRuleGroups) Validate() error {
	return dara.Validate(s)
}
