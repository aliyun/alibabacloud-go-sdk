// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteArchiveRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *DeleteArchiveRuleRequest
	GetAnalyzerName() *string
	SetRuleName(v string) *DeleteArchiveRuleRequest
	GetRuleName() *string
}

type DeleteArchiveRuleRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyser1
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

func (s DeleteArchiveRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteArchiveRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteArchiveRuleRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *DeleteArchiveRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *DeleteArchiveRuleRequest) SetAnalyzerName(v string) *DeleteArchiveRuleRequest {
	s.AnalyzerName = &v
	return s
}

func (s *DeleteArchiveRuleRequest) SetRuleName(v string) *DeleteArchiveRuleRequest {
	s.RuleName = &v
	return s
}

func (s *DeleteArchiveRuleRequest) Validate() error {
	return dara.Validate(s)
}
