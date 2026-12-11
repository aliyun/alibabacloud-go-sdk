// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *AddCollaborationGroupAgentsRequest
	GetAgentNames() []*string
	SetAppToken(v string) *AddCollaborationGroupAgentsRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *AddCollaborationGroupAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *AddCollaborationGroupAgentsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *AddCollaborationGroupAgentsRequest
	GetTenantId() *string
}

type AddCollaborationGroupAgentsRequest struct {
	// The technical names of the digital employees. Submit 1 to 10 items.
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

func (s AddCollaborationGroupAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupAgentsRequest) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupAgentsRequest) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *AddCollaborationGroupAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *AddCollaborationGroupAgentsRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *AddCollaborationGroupAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *AddCollaborationGroupAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *AddCollaborationGroupAgentsRequest) SetAgentNames(v []*string) *AddCollaborationGroupAgentsRequest {
	s.AgentNames = v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) SetAppToken(v string) *AddCollaborationGroupAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) SetCollaborationGroupId(v string) *AddCollaborationGroupAgentsRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) SetOpsUserCode(v string) *AddCollaborationGroupAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) SetOpsUserId(v string) *AddCollaborationGroupAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) SetTenantId(v string) *AddCollaborationGroupAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *AddCollaborationGroupAgentsRequest) Validate() error {
	return dara.Validate(s)
}
