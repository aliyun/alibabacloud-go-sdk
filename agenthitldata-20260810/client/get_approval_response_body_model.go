// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetApprovalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActionPlan(v string) *GetApprovalResponseBody
	GetActionPlan() *string
	SetAgentScene(v string) *GetApprovalResponseBody
	GetAgentScene() *string
	SetApprovalReqId(v string) *GetApprovalResponseBody
	GetApprovalReqId() *string
	SetApprovedAt(v string) *GetApprovalResponseBody
	GetApprovedAt() *string
	SetApproverPrincipalId(v string) *GetApprovalResponseBody
	GetApproverPrincipalId() *string
	SetApproverPrincipalName(v string) *GetApprovalResponseBody
	GetApproverPrincipalName() *string
	SetApproverPrincipalType(v string) *GetApprovalResponseBody
	GetApproverPrincipalType() *string
	SetAssignedApproverInfo(v *GetApprovalResponseBodyAssignedApproverInfo) *GetApprovalResponseBody
	GetAssignedApproverInfo() *GetApprovalResponseBodyAssignedApproverInfo
	SetClientAgentName(v string) *GetApprovalResponseBody
	GetClientAgentName() *string
	SetCreatedAt(v string) *GetApprovalResponseBody
	GetCreatedAt() *string
	SetDescription(v string) *GetApprovalResponseBody
	GetDescription() *string
	SetExpiredAt(v string) *GetApprovalResponseBody
	GetExpiredAt() *string
	SetRegionId(v string) *GetApprovalResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetApprovalResponseBody
	GetRequestId() *string
	SetRequesterPrincipalId(v string) *GetApprovalResponseBody
	GetRequesterPrincipalId() *string
	SetRequesterPrincipalName(v string) *GetApprovalResponseBody
	GetRequesterPrincipalName() *string
	SetRequesterPrincipalType(v string) *GetApprovalResponseBody
	GetRequesterPrincipalType() *string
	SetRiskSummary(v string) *GetApprovalResponseBody
	GetRiskSummary() *string
	SetServerAgentName(v string) *GetApprovalResponseBody
	GetServerAgentName() *string
	SetStatus(v string) *GetApprovalResponseBody
	GetStatus() *string
	SetTitle(v string) *GetApprovalResponseBody
	GetTitle() *string
}

type GetApprovalResponseBody struct {
	// The action plan submitted for approval, which lists the actions to be executed.
	//
	// example:
	//
	// Actions requiring approval (1 item)
	//
	// ECS API calls (1 item)
	//
	// - Call DeleteInstance 1 time (version: 2014-05-26)
	ActionPlan *string `json:"ActionPlan,omitempty" xml:"ActionPlan,omitempty"`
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
	// The ID of the approval ticket. You can use this ID to query the details of the approval ticket or process the approval ticket.
	//
	// example:
	//
	// APR-cn-hangzhou-00000000-0000-4000-8000-000000000001
	ApprovalReqId *string `json:"ApprovalReqId,omitempty" xml:"ApprovalReqId,omitempty"`
	// The time when the approval ticket was actually processed. This field may have a value when the ticket is approved, rejected, or recalled. Approval tickets created in a region use UTC time. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2026-09-09T11:50:00Z
	ApprovedAt *string `json:"ApprovedAt,omitempty" xml:"ApprovedAt,omitempty"`
	// The identifier of the principal that actually performed the approve, reject, or recall operation.
	//
	// example:
	//
	// 20000001****
	ApproverPrincipalId *string `json:"ApproverPrincipalId,omitempty" xml:"ApproverPrincipalId,omitempty"`
	// The RAM username of the user who actually processed the approval ticket. This field is returned only when the username can be queried.
	//
	// example:
	//
	// demo-approver
	ApproverPrincipalName *string `json:"ApproverPrincipalName,omitempty" xml:"ApproverPrincipalName,omitempty"`
	// The type of the principal that actually processed the approval ticket. This type and ApproverPrincipalId together identify the actual processor.
	//
	// example:
	//
	// sub
	ApproverPrincipalType *string `json:"ApproverPrincipalType,omitempty" xml:"ApproverPrincipalType,omitempty"`
	// The information about the assigned approvers configured for the approval ticket.
	AssignedApproverInfo *GetApprovalResponseBodyAssignedApproverInfo `json:"AssignedApproverInfo,omitempty" xml:"AssignedApproverInfo,omitempty" type:"Struct"`
	// The name of the client agent that initiated the operation.
	//
	// example:
	//
	// demo-client-agent
	ClientAgentName *string `json:"ClientAgentName,omitempty" xml:"ClientAgentName,omitempty"`
	// The creation time of the approval ticket. Approval tickets created in a region use UTC time. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2026-09-09T11:45:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The description of the action plan provided by the initiator when submitting the approval ticket.
	//
	// example:
	//
	// Clean up temporary ECS instances after testing is complete
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The expiration time of the approval ticket. Approval tickets created in a region use UTC time. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2026-09-09T12:00:00Z
	ExpiredAt *string `json:"ExpiredAt,omitempty" xml:"ExpiredAt,omitempty"`
	// The ID of the Alibaba Cloud region to which the approval ticket belongs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the request. You can use the ID to associate requests and troubleshoot issues.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The identifier of the principal that initiated the approval ticket. This ID and RequesterPrincipalType together identify the initiator.
	//
	// example:
	//
	// 20000000****
	RequesterPrincipalId *string `json:"RequesterPrincipalId,omitempty" xml:"RequesterPrincipalId,omitempty"`
	// The RAM username of the user who initiated the approval. This field is returned only when the username can be queried.
	//
	// example:
	//
	// demo-requester
	RequesterPrincipalName *string `json:"RequesterPrincipalName,omitempty" xml:"RequesterPrincipalName,omitempty"`
	// The type of the principal that initiated the approval ticket. Valid values:
	//
	// - sub: RAM user.
	//
	// - customer: Alibaba Cloud account.
	//
	// - AssumedRoleUser: session principal that assumes a RAM role.
	//
	// example:
	//
	// sub
	RequesterPrincipalType *string `json:"RequesterPrincipalType,omitempty" xml:"RequesterPrincipalType,omitempty"`
	// The risk summary of the action plan, which summarizes the actions in the plan and the actions that require approval.
	//
	// example:
	//
	// A total of 1 action, all of which require approval: 1 ECS API call
	RiskSummary *string `json:"RiskSummary,omitempty" xml:"RiskSummary,omitempty"`
	// The name of the server agent involved in the operation.
	//
	// example:
	//
	// demo-server-agent
	ServerAgentName *string `json:"ServerAgentName,omitempty" xml:"ServerAgentName,omitempty"`
	// The current status of the approval ticket. Valid values:
	//
	// - PENDING: Pending.
	//
	// - APPROVED: Approved.
	//
	// - REJECTED: Rejected.
	//
	// - RECALLED: Recalled.
	//
	// - EXPIRED: Expired.
	//
	// example:
	//
	// APPROVED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The title of the approval ticket, which summarizes the action plan submitted for approval.
	//
	// example:
	//
	// Clean up ECS instances in the test environment
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s GetApprovalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetApprovalResponseBody) GoString() string {
	return s.String()
}

func (s *GetApprovalResponseBody) GetActionPlan() *string {
	return s.ActionPlan
}

func (s *GetApprovalResponseBody) GetAgentScene() *string {
	return s.AgentScene
}

func (s *GetApprovalResponseBody) GetApprovalReqId() *string {
	return s.ApprovalReqId
}

func (s *GetApprovalResponseBody) GetApprovedAt() *string {
	return s.ApprovedAt
}

func (s *GetApprovalResponseBody) GetApproverPrincipalId() *string {
	return s.ApproverPrincipalId
}

func (s *GetApprovalResponseBody) GetApproverPrincipalName() *string {
	return s.ApproverPrincipalName
}

func (s *GetApprovalResponseBody) GetApproverPrincipalType() *string {
	return s.ApproverPrincipalType
}

func (s *GetApprovalResponseBody) GetAssignedApproverInfo() *GetApprovalResponseBodyAssignedApproverInfo {
	return s.AssignedApproverInfo
}

func (s *GetApprovalResponseBody) GetClientAgentName() *string {
	return s.ClientAgentName
}

func (s *GetApprovalResponseBody) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetApprovalResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetApprovalResponseBody) GetExpiredAt() *string {
	return s.ExpiredAt
}

func (s *GetApprovalResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetApprovalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetApprovalResponseBody) GetRequesterPrincipalId() *string {
	return s.RequesterPrincipalId
}

func (s *GetApprovalResponseBody) GetRequesterPrincipalName() *string {
	return s.RequesterPrincipalName
}

func (s *GetApprovalResponseBody) GetRequesterPrincipalType() *string {
	return s.RequesterPrincipalType
}

func (s *GetApprovalResponseBody) GetRiskSummary() *string {
	return s.RiskSummary
}

func (s *GetApprovalResponseBody) GetServerAgentName() *string {
	return s.ServerAgentName
}

func (s *GetApprovalResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetApprovalResponseBody) GetTitle() *string {
	return s.Title
}

func (s *GetApprovalResponseBody) SetActionPlan(v string) *GetApprovalResponseBody {
	s.ActionPlan = &v
	return s
}

func (s *GetApprovalResponseBody) SetAgentScene(v string) *GetApprovalResponseBody {
	s.AgentScene = &v
	return s
}

func (s *GetApprovalResponseBody) SetApprovalReqId(v string) *GetApprovalResponseBody {
	s.ApprovalReqId = &v
	return s
}

func (s *GetApprovalResponseBody) SetApprovedAt(v string) *GetApprovalResponseBody {
	s.ApprovedAt = &v
	return s
}

func (s *GetApprovalResponseBody) SetApproverPrincipalId(v string) *GetApprovalResponseBody {
	s.ApproverPrincipalId = &v
	return s
}

func (s *GetApprovalResponseBody) SetApproverPrincipalName(v string) *GetApprovalResponseBody {
	s.ApproverPrincipalName = &v
	return s
}

func (s *GetApprovalResponseBody) SetApproverPrincipalType(v string) *GetApprovalResponseBody {
	s.ApproverPrincipalType = &v
	return s
}

func (s *GetApprovalResponseBody) SetAssignedApproverInfo(v *GetApprovalResponseBodyAssignedApproverInfo) *GetApprovalResponseBody {
	s.AssignedApproverInfo = v
	return s
}

func (s *GetApprovalResponseBody) SetClientAgentName(v string) *GetApprovalResponseBody {
	s.ClientAgentName = &v
	return s
}

func (s *GetApprovalResponseBody) SetCreatedAt(v string) *GetApprovalResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *GetApprovalResponseBody) SetDescription(v string) *GetApprovalResponseBody {
	s.Description = &v
	return s
}

func (s *GetApprovalResponseBody) SetExpiredAt(v string) *GetApprovalResponseBody {
	s.ExpiredAt = &v
	return s
}

func (s *GetApprovalResponseBody) SetRegionId(v string) *GetApprovalResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetApprovalResponseBody) SetRequestId(v string) *GetApprovalResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetApprovalResponseBody) SetRequesterPrincipalId(v string) *GetApprovalResponseBody {
	s.RequesterPrincipalId = &v
	return s
}

func (s *GetApprovalResponseBody) SetRequesterPrincipalName(v string) *GetApprovalResponseBody {
	s.RequesterPrincipalName = &v
	return s
}

func (s *GetApprovalResponseBody) SetRequesterPrincipalType(v string) *GetApprovalResponseBody {
	s.RequesterPrincipalType = &v
	return s
}

func (s *GetApprovalResponseBody) SetRiskSummary(v string) *GetApprovalResponseBody {
	s.RiskSummary = &v
	return s
}

func (s *GetApprovalResponseBody) SetServerAgentName(v string) *GetApprovalResponseBody {
	s.ServerAgentName = &v
	return s
}

func (s *GetApprovalResponseBody) SetStatus(v string) *GetApprovalResponseBody {
	s.Status = &v
	return s
}

func (s *GetApprovalResponseBody) SetTitle(v string) *GetApprovalResponseBody {
	s.Title = &v
	return s
}

func (s *GetApprovalResponseBody) Validate() error {
	if s.AssignedApproverInfo != nil {
		if err := s.AssignedApproverInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetApprovalResponseBodyAssignedApproverInfo struct {
	// The list of assigned approvers. Each item describes a principal assigned to process the approval ticket.
	Approvers []*GetApprovalResponseBodyAssignedApproverInfoApprovers `json:"Approvers,omitempty" xml:"Approvers,omitempty" type:"Repeated"`
}

func (s GetApprovalResponseBodyAssignedApproverInfo) String() string {
	return dara.Prettify(s)
}

func (s GetApprovalResponseBodyAssignedApproverInfo) GoString() string {
	return s.String()
}

func (s *GetApprovalResponseBodyAssignedApproverInfo) GetApprovers() []*GetApprovalResponseBodyAssignedApproverInfoApprovers {
	return s.Approvers
}

func (s *GetApprovalResponseBodyAssignedApproverInfo) SetApprovers(v []*GetApprovalResponseBodyAssignedApproverInfoApprovers) *GetApprovalResponseBodyAssignedApproverInfo {
	s.Approvers = v
	return s
}

func (s *GetApprovalResponseBodyAssignedApproverInfo) Validate() error {
	if s.Approvers != nil {
		for _, item := range s.Approvers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetApprovalResponseBodyAssignedApproverInfoApprovers struct {
	// The principal identifier of the assigned approver.
	//
	// example:
	//
	// 20000001****
	ApproverPrincipalId *string `json:"ApproverPrincipalId,omitempty" xml:"ApproverPrincipalId,omitempty"`
	// The RAM username of the assigned approver. This field is returned only when the username can be queried.
	//
	// example:
	//
	// demo-approver
	ApproverPrincipalName *string `json:"ApproverPrincipalName,omitempty" xml:"ApproverPrincipalName,omitempty"`
	// The principal type of the assigned approver.
	//
	// example:
	//
	// sub
	ApproverPrincipalType *string `json:"ApproverPrincipalType,omitempty" xml:"ApproverPrincipalType,omitempty"`
}

func (s GetApprovalResponseBodyAssignedApproverInfoApprovers) String() string {
	return dara.Prettify(s)
}

func (s GetApprovalResponseBodyAssignedApproverInfoApprovers) GoString() string {
	return s.String()
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) GetApproverPrincipalId() *string {
	return s.ApproverPrincipalId
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) GetApproverPrincipalName() *string {
	return s.ApproverPrincipalName
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) GetApproverPrincipalType() *string {
	return s.ApproverPrincipalType
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) SetApproverPrincipalId(v string) *GetApprovalResponseBodyAssignedApproverInfoApprovers {
	s.ApproverPrincipalId = &v
	return s
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) SetApproverPrincipalName(v string) *GetApprovalResponseBodyAssignedApproverInfoApprovers {
	s.ApproverPrincipalName = &v
	return s
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) SetApproverPrincipalType(v string) *GetApprovalResponseBodyAssignedApproverInfoApprovers {
	s.ApproverPrincipalType = &v
	return s
}

func (s *GetApprovalResponseBodyAssignedApproverInfoApprovers) Validate() error {
	return dara.Validate(s)
}
