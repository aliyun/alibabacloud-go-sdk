// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupAgentsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNamesShrink(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetAgentNamesShrink() *string
	SetAppToken(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RemoveCollaborationGroupAgentsShrinkRequest
	GetTenantId() *string
}

type RemoveCollaborationGroupAgentsShrinkRequest struct {
	// The technical names of the digital employees. Specify 1 to 10 items.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNamesShrink *string `json:"agentNames,omitempty" xml:"agentNames,omitempty"`
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user by using opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The user code of the proxied user in the tenant. This parameter is used only when the application is configured to proxy by external user code.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. This parameter is used only when the application is configured to proxy by platform user ID.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, a valid tenant is resolved based on the existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RemoveCollaborationGroupAgentsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupAgentsShrinkRequest) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetAgentNamesShrink() *string {
	return s.AgentNamesShrink
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetAgentNamesShrink(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.AgentNamesShrink = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetAppToken(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetOpsUserCode(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetOpsUserId(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) SetTenantId(v string) *RemoveCollaborationGroupAgentsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
