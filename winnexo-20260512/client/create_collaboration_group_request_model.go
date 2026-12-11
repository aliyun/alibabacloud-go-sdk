// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCollaborationGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *CreateCollaborationGroupRequest
	GetAgentNames() []*string
	SetAppToken(v string) *CreateCollaborationGroupRequest
	GetAppToken() *string
	SetGoal(v string) *CreateCollaborationGroupRequest
	GetGoal() *string
	SetMemberUserIds(v []*string) *CreateCollaborationGroupRequest
	GetMemberUserIds() []*string
	SetName(v string) *CreateCollaborationGroupRequest
	GetName() *string
	SetOpsUserCode(v string) *CreateCollaborationGroupRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateCollaborationGroupRequest
	GetOpsUserId() *string
	SetTenantId(v string) *CreateCollaborationGroupRequest
	GetTenantId() *string
}

type CreateCollaborationGroupRequest struct {
	// The technical names of the digital employees to bind. Submit 1 to 10 items.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user through opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The workspace goal. If omitted, no goal is set.
	//
	// example:
	//
	// Follow up on key opportunities weekly
	Goal *string `json:"goal,omitempty" xml:"goal,omitempty"`
	// The platform user IDs of additional human members.
	//
	// example:
	//
	// ["10101","10102"]
	MemberUserIds []*string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty" type:"Repeated"`
	// The workspace name. The length must be 1 to 128 characters after leading and trailing whitespaces are removed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sales collaboration workspace
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The user code of the proxied user within the tenant. Use this parameter only when the application is configured to proxy by external user code.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. Use this parameter only when the application is configured to proxy by platform user ID.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If omitted, a valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateCollaborationGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCollaborationGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateCollaborationGroupRequest) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *CreateCollaborationGroupRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateCollaborationGroupRequest) GetGoal() *string {
	return s.Goal
}

func (s *CreateCollaborationGroupRequest) GetMemberUserIds() []*string {
	return s.MemberUserIds
}

func (s *CreateCollaborationGroupRequest) GetName() *string {
	return s.Name
}

func (s *CreateCollaborationGroupRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateCollaborationGroupRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateCollaborationGroupRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateCollaborationGroupRequest) SetAgentNames(v []*string) *CreateCollaborationGroupRequest {
	s.AgentNames = v
	return s
}

func (s *CreateCollaborationGroupRequest) SetAppToken(v string) *CreateCollaborationGroupRequest {
	s.AppToken = &v
	return s
}

func (s *CreateCollaborationGroupRequest) SetGoal(v string) *CreateCollaborationGroupRequest {
	s.Goal = &v
	return s
}

func (s *CreateCollaborationGroupRequest) SetMemberUserIds(v []*string) *CreateCollaborationGroupRequest {
	s.MemberUserIds = v
	return s
}

func (s *CreateCollaborationGroupRequest) SetName(v string) *CreateCollaborationGroupRequest {
	s.Name = &v
	return s
}

func (s *CreateCollaborationGroupRequest) SetOpsUserCode(v string) *CreateCollaborationGroupRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateCollaborationGroupRequest) SetOpsUserId(v string) *CreateCollaborationGroupRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateCollaborationGroupRequest) SetTenantId(v string) *CreateCollaborationGroupRequest {
	s.TenantId = &v
	return s
}

func (s *CreateCollaborationGroupRequest) Validate() error {
	return dara.Validate(s)
}
