// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCollaborationGroupShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNamesShrink(v string) *CreateCollaborationGroupShrinkRequest
	GetAgentNamesShrink() *string
	SetAppToken(v string) *CreateCollaborationGroupShrinkRequest
	GetAppToken() *string
	SetGoal(v string) *CreateCollaborationGroupShrinkRequest
	GetGoal() *string
	SetMemberUserIdsShrink(v string) *CreateCollaborationGroupShrinkRequest
	GetMemberUserIdsShrink() *string
	SetName(v string) *CreateCollaborationGroupShrinkRequest
	GetName() *string
	SetOpsUserCode(v string) *CreateCollaborationGroupShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateCollaborationGroupShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *CreateCollaborationGroupShrinkRequest
	GetTenantId() *string
}

type CreateCollaborationGroupShrinkRequest struct {
	// The technical names of the digital employees to bind. Submit 1 to 10 items.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNamesShrink *string `json:"agentNames,omitempty" xml:"agentNames,omitempty"`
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
	MemberUserIdsShrink *string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty"`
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

func (s CreateCollaborationGroupShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCollaborationGroupShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateCollaborationGroupShrinkRequest) GetAgentNamesShrink() *string {
	return s.AgentNamesShrink
}

func (s *CreateCollaborationGroupShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateCollaborationGroupShrinkRequest) GetGoal() *string {
	return s.Goal
}

func (s *CreateCollaborationGroupShrinkRequest) GetMemberUserIdsShrink() *string {
	return s.MemberUserIdsShrink
}

func (s *CreateCollaborationGroupShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateCollaborationGroupShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateCollaborationGroupShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateCollaborationGroupShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateCollaborationGroupShrinkRequest) SetAgentNamesShrink(v string) *CreateCollaborationGroupShrinkRequest {
	s.AgentNamesShrink = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetAppToken(v string) *CreateCollaborationGroupShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetGoal(v string) *CreateCollaborationGroupShrinkRequest {
	s.Goal = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetMemberUserIdsShrink(v string) *CreateCollaborationGroupShrinkRequest {
	s.MemberUserIdsShrink = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetName(v string) *CreateCollaborationGroupShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetOpsUserCode(v string) *CreateCollaborationGroupShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetOpsUserId(v string) *CreateCollaborationGroupShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) SetTenantId(v string) *CreateCollaborationGroupShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateCollaborationGroupShrinkRequest) Validate() error {
	return dara.Validate(s)
}
