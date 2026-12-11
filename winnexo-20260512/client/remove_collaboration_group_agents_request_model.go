// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *RemoveCollaborationGroupAgentsRequest
	GetAgentNames() []*string
	SetAppToken(v string) *RemoveCollaborationGroupAgentsRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *RemoveCollaborationGroupAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RemoveCollaborationGroupAgentsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RemoveCollaborationGroupAgentsRequest
	GetTenantId() *string
}

type RemoveCollaborationGroupAgentsRequest struct {
	// The technical names of the digital employees. Specify 1 to 10 items.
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

func (s RemoveCollaborationGroupAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupAgentsRequest) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupAgentsRequest) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *RemoveCollaborationGroupAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RemoveCollaborationGroupAgentsRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RemoveCollaborationGroupAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RemoveCollaborationGroupAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveCollaborationGroupAgentsRequest) SetAgentNames(v []*string) *RemoveCollaborationGroupAgentsRequest {
	s.AgentNames = v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) SetAppToken(v string) *RemoveCollaborationGroupAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) SetCollaborationGroupId(v string) *RemoveCollaborationGroupAgentsRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) SetOpsUserCode(v string) *RemoveCollaborationGroupAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) SetOpsUserId(v string) *RemoveCollaborationGroupAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) SetTenantId(v string) *RemoveCollaborationGroupAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsRequest) Validate() error {
	return dara.Validate(s)
}
