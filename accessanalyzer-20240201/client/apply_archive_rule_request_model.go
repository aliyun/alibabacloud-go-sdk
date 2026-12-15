// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyArchiveRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *ApplyArchiveRuleRequest
	GetAnalyzerName() *string
	SetRuleName(v string) *ApplyArchiveRuleRequest
	GetRuleName() *string
}

type ApplyArchiveRuleRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer1
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The name of the archive rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule1
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s ApplyArchiveRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ApplyArchiveRuleRequest) GoString() string {
	return s.String()
}

func (s *ApplyArchiveRuleRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *ApplyArchiveRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ApplyArchiveRuleRequest) SetAnalyzerName(v string) *ApplyArchiveRuleRequest {
	s.AnalyzerName = &v
	return s
}

func (s *ApplyArchiveRuleRequest) SetRuleName(v string) *ApplyArchiveRuleRequest {
	s.RuleName = &v
	return s
}

func (s *ApplyArchiveRuleRequest) Validate() error {
	return dara.Validate(s)
}
