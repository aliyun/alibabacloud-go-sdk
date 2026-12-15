// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArchiveRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArchiveRules(v []*ListArchiveRulesResponseBodyArchiveRules) *ListArchiveRulesResponseBody
	GetArchiveRules() []*ListArchiveRulesResponseBodyArchiveRules
	SetNextToken(v string) *ListArchiveRulesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListArchiveRulesResponseBody
	GetRequestId() *string
}

type ListArchiveRulesResponseBody struct {
	// The list of archive rules.
	ArchiveRules []*ListArchiveRulesResponseBodyArchiveRules `json:"ArchiveRules,omitempty" xml:"ArchiveRules,omitempty" type:"Repeated"`
	// The pagination token.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListArchiveRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListArchiveRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListArchiveRulesResponseBody) GetArchiveRules() []*ListArchiveRulesResponseBodyArchiveRules {
	return s.ArchiveRules
}

func (s *ListArchiveRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArchiveRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListArchiveRulesResponseBody) SetArchiveRules(v []*ListArchiveRulesResponseBodyArchiveRules) *ListArchiveRulesResponseBody {
	s.ArchiveRules = v
	return s
}

func (s *ListArchiveRulesResponseBody) SetNextToken(v string) *ListArchiveRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListArchiveRulesResponseBody) SetRequestId(v string) *ListArchiveRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListArchiveRulesResponseBody) Validate() error {
	if s.ArchiveRules != nil {
		for _, item := range s.ArchiveRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListArchiveRulesResponseBodyArchiveRules struct {
	// The time when the archive rule was created. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2024-02-01T08:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The list of filter conditions for the rule.
	Filter []*ListArchiveRulesResponseBodyArchiveRulesFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The name of the archive rule.
	//
	// example:
	//
	// ArchivePublicAccess
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The time when the archive rule was last updated. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2024-03-01T10:00:00Z
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s ListArchiveRulesResponseBodyArchiveRules) String() string {
	return dara.Prettify(s)
}

func (s ListArchiveRulesResponseBodyArchiveRules) GoString() string {
	return s.String()
}

func (s *ListArchiveRulesResponseBodyArchiveRules) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *ListArchiveRulesResponseBodyArchiveRules) GetFilter() []*ListArchiveRulesResponseBodyArchiveRulesFilter {
	return s.Filter
}

func (s *ListArchiveRulesResponseBodyArchiveRules) GetRuleName() *string {
	return s.RuleName
}

func (s *ListArchiveRulesResponseBodyArchiveRules) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *ListArchiveRulesResponseBodyArchiveRules) SetCreatedTime(v string) *ListArchiveRulesResponseBodyArchiveRules {
	s.CreatedTime = &v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRules) SetFilter(v []*ListArchiveRulesResponseBodyArchiveRulesFilter) *ListArchiveRulesResponseBodyArchiveRules {
	s.Filter = v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRules) SetRuleName(v string) *ListArchiveRulesResponseBodyArchiveRules {
	s.RuleName = &v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRules) SetUpdatedTime(v string) *ListArchiveRulesResponseBodyArchiveRules {
	s.UpdatedTime = &v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRules) Validate() error {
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

type ListArchiveRulesResponseBodyArchiveRulesFilter struct {
	// The field name of the filter condition.
	//
	// example:
	//
	// ResourceType
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The match type.
	//
	// example:
	//
	// Equals
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The list of values for the filter condition.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListArchiveRulesResponseBodyArchiveRulesFilter) String() string {
	return dara.Prettify(s)
}

func (s ListArchiveRulesResponseBodyArchiveRulesFilter) GoString() string {
	return s.String()
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) GetKey() *string {
	return s.Key
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) GetMatchType() *string {
	return s.MatchType
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) GetValues() []*string {
	return s.Values
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) SetKey(v string) *ListArchiveRulesResponseBodyArchiveRulesFilter {
	s.Key = &v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) SetMatchType(v string) *ListArchiveRulesResponseBodyArchiveRulesFilter {
	s.MatchType = &v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) SetValues(v []*string) *ListArchiveRulesResponseBodyArchiveRulesFilter {
	s.Values = v
	return s
}

func (s *ListArchiveRulesResponseBodyArchiveRulesFilter) Validate() error {
	return dara.Validate(s)
}
