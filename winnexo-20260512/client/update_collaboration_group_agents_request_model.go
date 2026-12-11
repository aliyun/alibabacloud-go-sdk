// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *UpdateCollaborationGroupAgentsRequest
	GetAgentNames() []*string
	SetAppToken(v string) *UpdateCollaborationGroupAgentsRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsRequest
	GetCollaborationGroupId() *string
	SetExpectedVersion(v int64) *UpdateCollaborationGroupAgentsRequest
	GetExpectedVersion() *int64
	SetOpsUserCode(v string) *UpdateCollaborationGroupAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateCollaborationGroupAgentsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *UpdateCollaborationGroupAgentsRequest
	GetTenantId() *string
}

type UpdateCollaborationGroupAgentsRequest struct {
	// The technical names of the digital employees. Submit 1 to 10 items.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["sales_assistant"]
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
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

func (s UpdateCollaborationGroupAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupAgentsRequest) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupAgentsRequest) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *UpdateCollaborationGroupAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateCollaborationGroupAgentsRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *UpdateCollaborationGroupAgentsRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateCollaborationGroupAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateCollaborationGroupAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateCollaborationGroupAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateCollaborationGroupAgentsRequest) SetAgentNames(v []*string) *UpdateCollaborationGroupAgentsRequest {
	s.AgentNames = v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetAppToken(v string) *UpdateCollaborationGroupAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetCollaborationGroupId(v string) *UpdateCollaborationGroupAgentsRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetExpectedVersion(v int64) *UpdateCollaborationGroupAgentsRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetOpsUserCode(v string) *UpdateCollaborationGroupAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetOpsUserId(v string) *UpdateCollaborationGroupAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) SetTenantId(v string) *UpdateCollaborationGroupAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsRequest) Validate() error {
	return dara.Validate(s)
}
