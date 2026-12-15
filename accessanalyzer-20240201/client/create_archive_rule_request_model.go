// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateArchiveRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *CreateArchiveRuleRequest
	GetAnalyzerName() *string
	SetFilter(v []*CreateArchiveRuleRequestFilter) *CreateArchiveRuleRequest
	GetFilter() []*CreateArchiveRuleRequestFilter
	SetRuleName(v string) *CreateArchiveRuleRequest
	GetRuleName() *string
}

type CreateArchiveRuleRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer1
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The list of filter conditions.
	//
	// This parameter is required.
	Filter []*CreateArchiveRuleRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Repeated"`
	// The name of the archive rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule1
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s CreateArchiveRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateArchiveRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateArchiveRuleRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *CreateArchiveRuleRequest) GetFilter() []*CreateArchiveRuleRequestFilter {
	return s.Filter
}

func (s *CreateArchiveRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateArchiveRuleRequest) SetAnalyzerName(v string) *CreateArchiveRuleRequest {
	s.AnalyzerName = &v
	return s
}

func (s *CreateArchiveRuleRequest) SetFilter(v []*CreateArchiveRuleRequestFilter) *CreateArchiveRuleRequest {
	s.Filter = v
	return s
}

func (s *CreateArchiveRuleRequest) SetRuleName(v string) *CreateArchiveRuleRequest {
	s.RuleName = &v
	return s
}

func (s *CreateArchiveRuleRequest) Validate() error {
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

type CreateArchiveRuleRequestFilter struct {
	// The key used for filtering.
	//
	// This parameter is required.
	//
	// example:
	//
	// FindingType
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The match type.
	//
	// This parameter is required.
	//
	// example:
	//
	// Contains
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The list of match values. Each filter supports a maximum of 20 values. This parameter is not required when MatchType is set to Exists.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateArchiveRuleRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s CreateArchiveRuleRequestFilter) GoString() string {
	return s.String()
}

func (s *CreateArchiveRuleRequestFilter) GetKey() *string {
	return s.Key
}

func (s *CreateArchiveRuleRequestFilter) GetMatchType() *string {
	return s.MatchType
}

func (s *CreateArchiveRuleRequestFilter) GetValues() []*string {
	return s.Values
}

func (s *CreateArchiveRuleRequestFilter) SetKey(v string) *CreateArchiveRuleRequestFilter {
	s.Key = &v
	return s
}

func (s *CreateArchiveRuleRequestFilter) SetMatchType(v string) *CreateArchiveRuleRequestFilter {
	s.MatchType = &v
	return s
}

func (s *CreateArchiveRuleRequestFilter) SetValues(v []*string) *CreateArchiveRuleRequestFilter {
	s.Values = v
	return s
}

func (s *CreateArchiveRuleRequestFilter) Validate() error {
	return dara.Validate(s)
}
