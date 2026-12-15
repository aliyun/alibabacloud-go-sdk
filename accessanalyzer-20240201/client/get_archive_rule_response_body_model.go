// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetArchiveRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArchiveRule(v *GetArchiveRuleResponseBodyArchiveRule) *GetArchiveRuleResponseBody
	GetArchiveRule() *GetArchiveRuleResponseBodyArchiveRule
	SetRequestId(v string) *GetArchiveRuleResponseBody
	GetRequestId() *string
}

type GetArchiveRuleResponseBody struct {
	// The archive rule.
	ArchiveRule *GetArchiveRuleResponseBodyArchiveRule `json:"ArchiveRule,omitempty" xml:"ArchiveRule,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// B04F3228-49E3-5777-8DC6-91B83A9485D3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetArchiveRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetArchiveRuleResponseBody) GoString() string {
	return s.String()
}

func (s *GetArchiveRuleResponseBody) GetArchiveRule() *GetArchiveRuleResponseBodyArchiveRule {
	return s.ArchiveRule
}

func (s *GetArchiveRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetArchiveRuleResponseBody) SetArchiveRule(v *GetArchiveRuleResponseBodyArchiveRule) *GetArchiveRuleResponseBody {
	s.ArchiveRule = v
	return s
}

func (s *GetArchiveRuleResponseBody) SetRequestId(v string) *GetArchiveRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetArchiveRuleResponseBody) Validate() error {
	if s.ArchiveRule != nil {
		if err := s.ArchiveRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetArchiveRuleResponseBodyArchiveRule struct {
	// The time when the archive rule was created. The time is in ISO 8601 format and in UTC.
	//
	// example:
	//
	// 2026-05-18T07:56:59Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The list of filter conditions.
	Filter []*GetArchiveRuleResponseBodyArchiveRuleFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The name of the archive rule.
	//
	// example:
	//
	// rule-example
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The time when the archive rule was last updated. The time is in ISO 8601 format and in UTC.
	//
	// example:
	//
	// 2026-05-18T07:56:59Z
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s GetArchiveRuleResponseBodyArchiveRule) String() string {
	return dara.Prettify(s)
}

func (s GetArchiveRuleResponseBodyArchiveRule) GoString() string {
	return s.String()
}

func (s *GetArchiveRuleResponseBodyArchiveRule) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetArchiveRuleResponseBodyArchiveRule) GetFilter() []*GetArchiveRuleResponseBodyArchiveRuleFilter {
	return s.Filter
}

func (s *GetArchiveRuleResponseBodyArchiveRule) GetRuleName() *string {
	return s.RuleName
}

func (s *GetArchiveRuleResponseBodyArchiveRule) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *GetArchiveRuleResponseBodyArchiveRule) SetCreatedTime(v string) *GetArchiveRuleResponseBodyArchiveRule {
	s.CreatedTime = &v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRule) SetFilter(v []*GetArchiveRuleResponseBodyArchiveRuleFilter) *GetArchiveRuleResponseBodyArchiveRule {
	s.Filter = v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRule) SetRuleName(v string) *GetArchiveRuleResponseBodyArchiveRule {
	s.RuleName = &v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRule) SetUpdatedTime(v string) *GetArchiveRuleResponseBodyArchiveRule {
	s.UpdatedTime = &v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRule) Validate() error {
	if s.Filter != nil {
		for _, item := range s.Filter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetArchiveRuleResponseBodyArchiveRuleFilter struct {
	// The key used by the filter for matching.
	//
	// example:
	//
	// Finding Type
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The match type.
	//
	// example:
	//
	// Contains
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The list of match values. Each filter supports up to 20 values. This parameter is not required when MatchType is set to Exists.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s GetArchiveRuleResponseBodyArchiveRuleFilter) String() string {
	return dara.Prettify(s)
}

func (s GetArchiveRuleResponseBodyArchiveRuleFilter) GoString() string {
	return s.String()
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) GetKey() *string {
	return s.Key
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) GetMatchType() *string {
	return s.MatchType
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) GetValues() []*string {
	return s.Values
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) SetKey(v string) *GetArchiveRuleResponseBodyArchiveRuleFilter {
	s.Key = &v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) SetMatchType(v string) *GetArchiveRuleResponseBodyArchiveRuleFilter {
	s.MatchType = &v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) SetValues(v []*string) *GetArchiveRuleResponseBodyArchiveRuleFilter {
	s.Values = v
	return s
}

func (s *GetArchiveRuleResponseBodyArchiveRuleFilter) Validate() error {
	return dara.Validate(s)
}
