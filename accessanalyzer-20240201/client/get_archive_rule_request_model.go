// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetArchiveRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetArchiveRuleRequest
	GetAnalyzerName() *string
	SetRuleName(v string) *GetArchiveRuleRequest
	GetRuleName() *string
}

type GetArchiveRuleRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer-example
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The name of the archive rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule-example
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s GetArchiveRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetArchiveRuleRequest) GoString() string {
	return s.String()
}

func (s *GetArchiveRuleRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetArchiveRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *GetArchiveRuleRequest) SetAnalyzerName(v string) *GetArchiveRuleRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetArchiveRuleRequest) SetRuleName(v string) *GetArchiveRuleRequest {
	s.RuleName = &v
	return s
}

func (s *GetArchiveRuleRequest) Validate() error {
	return dara.Validate(s)
}
