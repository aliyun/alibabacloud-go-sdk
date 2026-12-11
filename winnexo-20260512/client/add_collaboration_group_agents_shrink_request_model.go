// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupAgentsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNamesShrink(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetAgentNamesShrink() *string
	SetAppToken(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *AddCollaborationGroupAgentsShrinkRequest
	GetTenantId() *string
}

type AddCollaborationGroupAgentsShrinkRequest struct {
	// The technical names of the digital employees. Submit 1 to 10 items.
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
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The user code of the proxied user within the tenant. Used only when the application is configured for external user code proxy.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. Used only when the application is configured for platform user ID proxy.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If omitted, the valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s AddCollaborationGroupAgentsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupAgentsShrinkRequest) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetAgentNamesShrink() *string {
	return s.AgentNamesShrink
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *AddCollaborationGroupAgentsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetAgentNamesShrink(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.AgentNamesShrink = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetAppToken(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetOpsUserCode(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetOpsUserId(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) SetTenantId(v string) *AddCollaborationGroupAgentsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *AddCollaborationGroupAgentsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
