// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApprovalsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApprovals(v []*ListApprovalsResponseBodyApprovals) *ListApprovalsResponseBody
	GetApprovals() []*ListApprovalsResponseBodyApprovals
	SetIsTruncated(v bool) *ListApprovalsResponseBody
	GetIsTruncated() *bool
	SetMaxResults(v int32) *ListApprovalsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListApprovalsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListApprovalsResponseBody
	GetRequestId() *string
}

type ListApprovalsResponseBody struct {
	// The list of approval summaries on the current page.
	Approvals []*ListApprovalsResponseBodyApprovals `json:"Approvals,omitempty" xml:"Approvals,omitempty" type:"Repeated"`
	// Indicates whether there is a next page. Valid values:
	//
	// - true: There is a next page. You can use the returned NextToken to continue the query.
	//
	// - false: The last page is reached.
	IsTruncated *bool `json:"IsTruncated,omitempty" xml:"IsTruncated,omitempty"`
	// The maximum number of approvals returned per page in the current query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next page. If IsTruncated is true, pass this value as is in the next ListApprovals request. The last page does not have a pagination token. The example is desensitized.
	//
	// example:
	//
	// QVJDLnsiYmVmb3Jl****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the API request, which is used to correlate requests and troubleshoot issues.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListApprovalsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListApprovalsResponseBody) GoString() string {
	return s.String()
}

func (s *ListApprovalsResponseBody) GetApprovals() []*ListApprovalsResponseBodyApprovals {
	return s.Approvals
}

func (s *ListApprovalsResponseBody) GetIsTruncated() *bool {
	return s.IsTruncated
}

func (s *ListApprovalsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApprovalsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApprovalsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListApprovalsResponseBody) SetApprovals(v []*ListApprovalsResponseBodyApprovals) *ListApprovalsResponseBody {
	s.Approvals = v
	return s
}

func (s *ListApprovalsResponseBody) SetIsTruncated(v bool) *ListApprovalsResponseBody {
	s.IsTruncated = &v
	return s
}

func (s *ListApprovalsResponseBody) SetMaxResults(v int32) *ListApprovalsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListApprovalsResponseBody) SetNextToken(v string) *ListApprovalsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListApprovalsResponseBody) SetRequestId(v string) *ListApprovalsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListApprovalsResponseBody) Validate() error {
	if s.Approvals != nil {
		for _, item := range s.Approvals {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListApprovalsResponseBodyApprovals struct {
	// The execution scenario of the agent.
	//
	// - Chat
	//
	// - ScheduledTask
	//
	// example:
	//
	// Chat
	AgentScene *string `json:"AgentScene,omitempty" xml:"AgentScene,omitempty"`
	// The approval ID. Use this ID to query approval details or process the approval.
	//
	// example:
	//
	// APR-cn-hangzhou-00000000-0000-4000-8000-000000000001
	ApprovalReqId *string `json:"ApprovalReqId,omitempty" xml:"ApprovalReqId,omitempty"`
	// The name of the client agent that initiated the operation.
	//
	// example:
	//
	// demo-client-agent
	ClientAgentName *string `json:"ClientAgentName,omitempty" xml:"ClientAgentName,omitempty"`
	// The creation time of the approval. Approvals created in a region use UTC time. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2026-09-09T11:45:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The expiration time of the approval. Approvals created in a region use UTC time. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2026-09-09T12:00:00Z
	ExpiredAt *string `json:"ExpiredAt,omitempty" xml:"ExpiredAt,omitempty"`
	// The ID of the Alibaba Cloud region to which the approval belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The identifier of the principal that initiated the approval. This identifier is used together with RequesterPrincipalType to identify the initiator.
	//
	// example:
	//
	// 20000000****
	RequesterPrincipalId *string `json:"RequesterPrincipalId,omitempty" xml:"RequesterPrincipalId,omitempty"`
	// The type of the principal that initiated the approval. Valid values:
	//
	// - sub: A RAM user.
	//
	// - customer: An Alibaba Cloud account.
	//
	// - AssumedRoleUser: A session principal that assumes a RAM role.
	//
	// example:
	//
	// sub
	RequesterPrincipalType *string `json:"RequesterPrincipalType,omitempty" xml:"RequesterPrincipalType,omitempty"`
	// The risk summary of the operation plan, which outlines the actions in the plan and the actions that require approval.
	//
	// example:
	//
	// A total of 1 action is included, all of which require approval: 1 ECS API call
	RiskSummary *string `json:"RiskSummary,omitempty" xml:"RiskSummary,omitempty"`
	// The name of the server agent involved in the operation.
	//
	// example:
	//
	// demo-server-agent
	ServerAgentName *string `json:"ServerAgentName,omitempty" xml:"ServerAgentName,omitempty"`
	// The current status of the approval. Valid values:
	//
	// - PENDING: The approval is pending.
	//
	// - APPROVED: The approval has been approved.
	//
	// - REJECTED: The approval has been rejected.
	//
	// - RECALLED: The approval has been recalled.
	//
	// - EXPIRED: The approval has expired.
	//
	// example:
	//
	// APPROVED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The title of the approval, which summarizes the operation plan submitted for approval.
	//
	// example:
	//
	// Clean up ECS instances in the test environment
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s ListApprovalsResponseBodyApprovals) String() string {
	return dara.Prettify(s)
}

func (s ListApprovalsResponseBodyApprovals) GoString() string {
	return s.String()
}

func (s *ListApprovalsResponseBodyApprovals) GetAgentScene() *string {
	return s.AgentScene
}

func (s *ListApprovalsResponseBodyApprovals) GetApprovalReqId() *string {
	return s.ApprovalReqId
}

func (s *ListApprovalsResponseBodyApprovals) GetClientAgentName() *string {
	return s.ClientAgentName
}

func (s *ListApprovalsResponseBodyApprovals) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListApprovalsResponseBodyApprovals) GetExpiredAt() *string {
	return s.ExpiredAt
}

func (s *ListApprovalsResponseBodyApprovals) GetRegionId() *string {
	return s.RegionId
}

func (s *ListApprovalsResponseBodyApprovals) GetRequesterPrincipalId() *string {
	return s.RequesterPrincipalId
}

func (s *ListApprovalsResponseBodyApprovals) GetRequesterPrincipalType() *string {
	return s.RequesterPrincipalType
}

func (s *ListApprovalsResponseBodyApprovals) GetRiskSummary() *string {
	return s.RiskSummary
}

func (s *ListApprovalsResponseBodyApprovals) GetServerAgentName() *string {
	return s.ServerAgentName
}

func (s *ListApprovalsResponseBodyApprovals) GetStatus() *string {
	return s.Status
}

func (s *ListApprovalsResponseBodyApprovals) GetTitle() *string {
	return s.Title
}

func (s *ListApprovalsResponseBodyApprovals) SetAgentScene(v string) *ListApprovalsResponseBodyApprovals {
	s.AgentScene = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetApprovalReqId(v string) *ListApprovalsResponseBodyApprovals {
	s.ApprovalReqId = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetClientAgentName(v string) *ListApprovalsResponseBodyApprovals {
	s.ClientAgentName = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetCreatedAt(v string) *ListApprovalsResponseBodyApprovals {
	s.CreatedAt = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetExpiredAt(v string) *ListApprovalsResponseBodyApprovals {
	s.ExpiredAt = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetRegionId(v string) *ListApprovalsResponseBodyApprovals {
	s.RegionId = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetRequesterPrincipalId(v string) *ListApprovalsResponseBodyApprovals {
	s.RequesterPrincipalId = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetRequesterPrincipalType(v string) *ListApprovalsResponseBodyApprovals {
	s.RequesterPrincipalType = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetRiskSummary(v string) *ListApprovalsResponseBodyApprovals {
	s.RiskSummary = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetServerAgentName(v string) *ListApprovalsResponseBodyApprovals {
	s.ServerAgentName = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetStatus(v string) *ListApprovalsResponseBodyApprovals {
	s.Status = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) SetTitle(v string) *ListApprovalsResponseBodyApprovals {
	s.Title = &v
	return s
}

func (s *ListApprovalsResponseBodyApprovals) Validate() error {
	return dara.Validate(s)
}
