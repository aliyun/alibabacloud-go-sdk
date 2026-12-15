// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFindingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFindings(v []*ListFindingsResponseBodyFindings) *ListFindingsResponseBody
	GetFindings() []*ListFindingsResponseBodyFindings
	SetNextToken(v string) *ListFindingsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListFindingsResponseBody
	GetRequestId() *string
}

type ListFindingsResponseBody struct {
	// The list of findings.
	Findings []*ListFindingsResponseBodyFindings `json:"Findings,omitempty" xml:"Findings,omitempty" type:"Repeated"`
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

func (s ListFindingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFindingsResponseBody) GoString() string {
	return s.String()
}

func (s *ListFindingsResponseBody) GetFindings() []*ListFindingsResponseBodyFindings {
	return s.Findings
}

func (s *ListFindingsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFindingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFindingsResponseBody) SetFindings(v []*ListFindingsResponseBodyFindings) *ListFindingsResponseBody {
	s.Findings = v
	return s
}

func (s *ListFindingsResponseBody) SetNextToken(v string) *ListFindingsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListFindingsResponseBody) SetRequestId(v string) *ListFindingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFindingsResponseBody) Validate() error {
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

type ListFindingsResponseBodyFindings struct {
	// The time when the resource was last analyzed. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2024-02-15T08:30:00Z
	AnalyzedTime *string `json:"AnalyzedTime,omitempty" xml:"AnalyzedTime,omitempty"`
	// The time when the finding was created. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2024-02-10T06:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The error message during analysis. This value is empty if no error occurred.
	//
	// example:
	//
	// ACCESS_DENIED
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// The type of the finding.
	//
	// example:
	//
	// ExternalAccess
	FindingType *string `json:"FindingType,omitempty" xml:"FindingType,omitempty"`
	// The unique identifier of the finding.
	//
	// example:
	//
	// 53218979-82fe-476d-bba5-09879ef24b66
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The Alibaba Cloud Resource Name (ARN) of the analyzed resource.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:my-bucket
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The account ID that owns the analyzed resource.
	//
	// example:
	//
	// 1234567890
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The type of the analyzed resource.
	//
	// example:
	//
	// ACS::RAM::Role
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The status of the finding. Valid values:
	//
	// - Active: Active.
	//
	// - Resolved: Resolved.
	//
	// - Archived: Archived.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the finding was last updated. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2024-02-15T08:30:00Z
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s ListFindingsResponseBodyFindings) String() string {
	return dara.Prettify(s)
}

func (s ListFindingsResponseBodyFindings) GoString() string {
	return s.String()
}

func (s *ListFindingsResponseBodyFindings) GetAnalyzedTime() *string {
	return s.AnalyzedTime
}

func (s *ListFindingsResponseBodyFindings) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *ListFindingsResponseBodyFindings) GetError() *string {
	return s.Error
}

func (s *ListFindingsResponseBodyFindings) GetFindingType() *string {
	return s.FindingType
}

func (s *ListFindingsResponseBodyFindings) GetId() *string {
	return s.Id
}

func (s *ListFindingsResponseBodyFindings) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *ListFindingsResponseBodyFindings) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ListFindingsResponseBodyFindings) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListFindingsResponseBodyFindings) GetStatus() *string {
	return s.Status
}

func (s *ListFindingsResponseBodyFindings) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *ListFindingsResponseBodyFindings) SetAnalyzedTime(v string) *ListFindingsResponseBodyFindings {
	s.AnalyzedTime = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetCreatedTime(v string) *ListFindingsResponseBodyFindings {
	s.CreatedTime = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetError(v string) *ListFindingsResponseBodyFindings {
	s.Error = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetFindingType(v string) *ListFindingsResponseBodyFindings {
	s.FindingType = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetId(v string) *ListFindingsResponseBodyFindings {
	s.Id = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetResourceArn(v string) *ListFindingsResponseBodyFindings {
	s.ResourceArn = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetResourceOwnerAccount(v string) *ListFindingsResponseBodyFindings {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetResourceType(v string) *ListFindingsResponseBodyFindings {
	s.ResourceType = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetStatus(v string) *ListFindingsResponseBodyFindings {
	s.Status = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) SetUpdatedTime(v string) *ListFindingsResponseBodyFindings {
	s.UpdatedTime = &v
	return s
}

func (s *ListFindingsResponseBodyFindings) Validate() error {
	return dara.Validate(s)
}
