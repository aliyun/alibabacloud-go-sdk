// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupAgentsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNamesShrink(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetAgentNamesShrink() *string
	SetAppToken(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetCollaborationGroupId() *string
	SetExpectedVersion(v int64) *UpdateCollaborationGroupAgentsShrinkRequest
	GetExpectedVersion() *int64
	SetOpsUserCode(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetOpsUserId() *string
	SetTenantId(v string) *UpdateCollaborationGroupAgentsShrinkRequest
	GetTenantId() *string
}

type UpdateCollaborationGroupAgentsShrinkRequest struct {
	// The technical names of the digital employees. Submit 1 to 10 items.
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
	// The workspace version in the management summary.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The user code of the proxied user within the tenant. This parameter is used only when the application is configured to proxy by external user code.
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
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, a valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateCollaborationGroupAgentsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupAgentsShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetAgentNamesShrink() *string {
	return s.AgentNamesShrink
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetAgentNamesShrink(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.AgentNamesShrink = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetAppToken(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetExpectedVersion(v int64) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetOpsUserCode(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetOpsUserId(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) SetTenantId(v string) *UpdateCollaborationGroupAgentsShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
