// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySemanticKnowledgeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentName(v string) *QuerySemanticKnowledgeRequest
	GetAgentName() *string
	SetAppToken(v string) *QuerySemanticKnowledgeRequest
	GetAppToken() *string
	SetGraphName(v string) *QuerySemanticKnowledgeRequest
	GetGraphName() *string
	SetOpsUserCode(v string) *QuerySemanticKnowledgeRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *QuerySemanticKnowledgeRequest
	GetOpsUserId() *string
	SetQuery(v string) *QuerySemanticKnowledgeRequest
	GetQuery() *string
	SetTenantId(v string) *QuerySemanticKnowledgeRequest
	GetTenantId() *string
}

type QuerySemanticKnowledgeRequest struct {
	// The name of the agent. You can call listAuthorizedAgents to obtain the list of USE permissions.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sample agent
	AgentName *string `json:"agentName,omitempty" xml:"agentName,omitempty"`
	// The platform application token issued by the console. If specified, the operation is executed with the identity of the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the graph. You can call listGraphs to obtain the graph name.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You can pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You can pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The natural language query.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, pass it explicitly by using --tenant-id.
	//
	// This parameter is required.
	//
	// example:
	//
	// 21577
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s QuerySemanticKnowledgeRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySemanticKnowledgeRequest) GoString() string {
	return s.String()
}

func (s *QuerySemanticKnowledgeRequest) GetAgentName() *string {
	return s.AgentName
}

func (s *QuerySemanticKnowledgeRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *QuerySemanticKnowledgeRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *QuerySemanticKnowledgeRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *QuerySemanticKnowledgeRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *QuerySemanticKnowledgeRequest) GetQuery() *string {
	return s.Query
}

func (s *QuerySemanticKnowledgeRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *QuerySemanticKnowledgeRequest) SetAgentName(v string) *QuerySemanticKnowledgeRequest {
	s.AgentName = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetAppToken(v string) *QuerySemanticKnowledgeRequest {
	s.AppToken = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetGraphName(v string) *QuerySemanticKnowledgeRequest {
	s.GraphName = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetOpsUserCode(v string) *QuerySemanticKnowledgeRequest {
	s.OpsUserCode = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetOpsUserId(v string) *QuerySemanticKnowledgeRequest {
	s.OpsUserId = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetQuery(v string) *QuerySemanticKnowledgeRequest {
	s.Query = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) SetTenantId(v string) *QuerySemanticKnowledgeRequest {
	s.TenantId = &v
	return s
}

func (s *QuerySemanticKnowledgeRequest) Validate() error {
	return dara.Validate(s)
}
