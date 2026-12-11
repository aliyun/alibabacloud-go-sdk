// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *GetAgentRequest
	GetAgentId() *string
	SetAppToken(v string) *GetAgentRequest
	GetAppToken() *string
	SetGraphName(v string) *GetAgentRequest
	GetGraphName() *string
	SetOperatingObjectName(v string) *GetAgentRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *GetAgentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetAgentRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetAgentRequest
	GetTenantId() *string
}

type GetAgentRequest struct {
	// The ID of the digital worker, represented as a decimal string. This parameter is mutually exclusive with operatingObjectName.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The platform application token issued by the console. When using an application proxy identity, specify the delegated user by opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The technical name of the graph used to distinguish historical workers with the same name. This parameter can be passed only when querying by operatingObjectName.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The technical name of the digital worker. This parameter is mutually exclusive with agentId. When querying historical workers with the same name, you can use this parameter together with graphName for precise positioning.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The user code of the delegated user within the tenant. This parameter is used only when the proxy identity type of the application is source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo user ID of the delegated user. This parameter is used only when the proxy identity type of the application is winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. If omitted, the default tenant of the caller is used. The caller must have access permissions for the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentRequest) GoString() string {
	return s.String()
}

func (s *GetAgentRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *GetAgentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetAgentRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *GetAgentRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *GetAgentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetAgentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetAgentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetAgentRequest) SetAgentId(v string) *GetAgentRequest {
	s.AgentId = &v
	return s
}

func (s *GetAgentRequest) SetAppToken(v string) *GetAgentRequest {
	s.AppToken = &v
	return s
}

func (s *GetAgentRequest) SetGraphName(v string) *GetAgentRequest {
	s.GraphName = &v
	return s
}

func (s *GetAgentRequest) SetOperatingObjectName(v string) *GetAgentRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *GetAgentRequest) SetOpsUserCode(v string) *GetAgentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetAgentRequest) SetOpsUserId(v string) *GetAgentRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetAgentRequest) SetTenantId(v string) *GetAgentRequest {
	s.TenantId = &v
	return s
}

func (s *GetAgentRequest) Validate() error {
	return dara.Validate(s)
}
