// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *DeleteAgentRequest
	GetAgentId() *string
	SetAppToken(v string) *DeleteAgentRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *DeleteAgentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *DeleteAgentRequest
	GetOpsUserId() *string
	SetTenantId(v string) *DeleteAgentRequest
	GetTenantId() *string
}

type DeleteAgentRequest struct {
	// The digital employee ID. Use a decimal string.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentRequest) GoString() string {
	return s.String()
}

func (s *DeleteAgentRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *DeleteAgentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *DeleteAgentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *DeleteAgentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *DeleteAgentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteAgentRequest) SetAgentId(v string) *DeleteAgentRequest {
	s.AgentId = &v
	return s
}

func (s *DeleteAgentRequest) SetAppToken(v string) *DeleteAgentRequest {
	s.AppToken = &v
	return s
}

func (s *DeleteAgentRequest) SetOpsUserCode(v string) *DeleteAgentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *DeleteAgentRequest) SetOpsUserId(v string) *DeleteAgentRequest {
	s.OpsUserId = &v
	return s
}

func (s *DeleteAgentRequest) SetTenantId(v string) *DeleteAgentRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteAgentRequest) Validate() error {
	return dara.Validate(s)
}
