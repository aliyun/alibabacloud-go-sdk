// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulAiAssessmentResultsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRuleNameList(v []*string) *DescribeVulAiAssessmentResultsRequest
	GetRuleNameList() []*string
	SetTypeList(v []*string) *DescribeVulAiAssessmentResultsRequest
	GetTypeList() []*string
}

type DescribeVulAiAssessmentResultsRequest struct {
	// The list of vulnerability names.
	RuleNameList []*string `json:"RuleNameList,omitempty" xml:"RuleNameList,omitempty" type:"Repeated"`
	// The list of vulnerability types.
	TypeList []*string `json:"TypeList,omitempty" xml:"TypeList,omitempty" type:"Repeated"`
}

func (s DescribeVulAiAssessmentResultsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulAiAssessmentResultsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulAiAssessmentResultsRequest) GetRuleNameList() []*string {
	return s.RuleNameList
}

func (s *DescribeVulAiAssessmentResultsRequest) GetTypeList() []*string {
	return s.TypeList
}

func (s *DescribeVulAiAssessmentResultsRequest) SetRuleNameList(v []*string) *DescribeVulAiAssessmentResultsRequest {
	s.RuleNameList = v
	return s
}

func (s *DescribeVulAiAssessmentResultsRequest) SetTypeList(v []*string) *DescribeVulAiAssessmentResultsRequest {
	s.TypeList = v
	return s
}

func (s *DescribeVulAiAssessmentResultsRequest) Validate() error {
	return dara.Validate(s)
}
