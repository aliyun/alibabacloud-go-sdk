// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateArchiveRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *UpdateArchiveRuleRequest
	GetAnalyzerName() *string
	SetFilter(v []*UpdateArchiveRuleRequestFilter) *UpdateArchiveRuleRequest
	GetFilter() []*UpdateArchiveRuleRequestFilter
	SetRuleName(v string) *UpdateArchiveRuleRequest
	GetRuleName() *string
}

type UpdateArchiveRuleRequest struct {
	// The name of the analyzer to which the archive rule belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The list of filter conditions.
	//
	// This parameter is required.
	Filter []*UpdateArchiveRuleRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The name of the archive rule to update.
	//
	// This parameter is required.
	//
	// example:
	//
	// ArchivePublicAccess
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s UpdateArchiveRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateArchiveRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateArchiveRuleRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *UpdateArchiveRuleRequest) GetFilter() []*UpdateArchiveRuleRequestFilter {
	return s.Filter
}

func (s *UpdateArchiveRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateArchiveRuleRequest) SetAnalyzerName(v string) *UpdateArchiveRuleRequest {
	s.AnalyzerName = &v
	return s
}

func (s *UpdateArchiveRuleRequest) SetFilter(v []*UpdateArchiveRuleRequestFilter) *UpdateArchiveRuleRequest {
	s.Filter = v
	return s
}

func (s *UpdateArchiveRuleRequest) SetRuleName(v string) *UpdateArchiveRuleRequest {
	s.RuleName = &v
	return s
}

func (s *UpdateArchiveRuleRequest) Validate() error {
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

type UpdateArchiveRuleRequestFilter struct {
	// The field name of the filter condition.
	//
	// This parameter is required.
	//
	// example:
	//
	// ResourceType
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The match type of the filter condition.
	//
	// This parameter is required.
	//
	// example:
	//
	// Equals
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The list of values for the filter condition.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s UpdateArchiveRuleRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s UpdateArchiveRuleRequestFilter) GoString() string {
	return s.String()
}

func (s *UpdateArchiveRuleRequestFilter) GetKey() *string {
	return s.Key
}

func (s *UpdateArchiveRuleRequestFilter) GetMatchType() *string {
	return s.MatchType
}

func (s *UpdateArchiveRuleRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *UpdateArchiveRuleRequestFilter) SetKey(v string) *UpdateArchiveRuleRequestFilter {
	s.Key = &v
	return s
}

func (s *UpdateArchiveRuleRequestFilter) SetMatchType(v string) *UpdateArchiveRuleRequestFilter {
	s.MatchType = &v
	return s
}

func (s *UpdateArchiveRuleRequestFilter) SetValues(v []*string) *UpdateArchiveRuleRequestFilter {
	s.Values = v
	return s
}

func (s *UpdateArchiveRuleRequestFilter) Validate() error {
	return dara.Validate(s)
}
