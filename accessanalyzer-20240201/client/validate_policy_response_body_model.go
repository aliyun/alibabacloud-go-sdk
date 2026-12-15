// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidatePolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFindings(v []*ValidatePolicyResponseBodyFindings) *ValidatePolicyResponseBody
	GetFindings() []*ValidatePolicyResponseBodyFindings
	SetNextToken(v string) *ValidatePolicyResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ValidatePolicyResponseBody
	GetRequestId() *string
}

type ValidatePolicyResponseBody struct {
	// The list of issues found during policy validation.
	Findings []*ValidatePolicyResponseBodyFindings `json:"Findings,omitempty" xml:"Findings,omitempty" type:"Repeated"`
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

func (s ValidatePolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ValidatePolicyResponseBody) GoString() string {
	return s.String()
}

func (s *ValidatePolicyResponseBody) GetFindings() []*ValidatePolicyResponseBodyFindings {
	return s.Findings
}

func (s *ValidatePolicyResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ValidatePolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ValidatePolicyResponseBody) SetFindings(v []*ValidatePolicyResponseBodyFindings) *ValidatePolicyResponseBody {
	s.Findings = v
	return s
}

func (s *ValidatePolicyResponseBody) SetNextToken(v string) *ValidatePolicyResponseBody {
	s.NextToken = &v
	return s
}

func (s *ValidatePolicyResponseBody) SetRequestId(v string) *ValidatePolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *ValidatePolicyResponseBody) Validate() error {
	if s.Findings != nil {
		for _, item := range s.Findings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ValidatePolicyResponseBodyFindings struct {
	// The type of the analysis result.
	//
	// example:
	//
	// Error
	FindingType *string `json:"FindingType,omitempty" xml:"FindingType,omitempty"`
	// The unique code of the issue that identifies the specific validation rule.
	//
	// example:
	//
	// INVALID_EFFECT
	IssueCode *string `json:"IssueCode,omitempty" xml:"IssueCode,omitempty"`
	// The list of path locations of the issue in the policy document.
	Paths []*string `json:"Paths,omitempty" xml:"Paths,omitempty" type:"Repeated"`
}

func (s ValidatePolicyResponseBodyFindings) String() string {
	return dara.Prettify(s)
}

func (s ValidatePolicyResponseBodyFindings) GoString() string {
	return s.String()
}

func (s *ValidatePolicyResponseBodyFindings) GetFindingType() *string {
	return s.FindingType
}

func (s *ValidatePolicyResponseBodyFindings) GetIssueCode() *string {
	return s.IssueCode
}

func (s *ValidatePolicyResponseBodyFindings) GetPaths() []*string {
	return s.Paths
}

func (s *ValidatePolicyResponseBodyFindings) SetFindingType(v string) *ValidatePolicyResponseBodyFindings {
	s.FindingType = &v
	return s
}

func (s *ValidatePolicyResponseBodyFindings) SetIssueCode(v string) *ValidatePolicyResponseBodyFindings {
	s.IssueCode = &v
	return s
}

func (s *ValidatePolicyResponseBodyFindings) SetPaths(v []*string) *ValidatePolicyResponseBodyFindings {
	s.Paths = v
	return s
}

func (s *ValidatePolicyResponseBodyFindings) Validate() error {
	return dara.Validate(s)
}
