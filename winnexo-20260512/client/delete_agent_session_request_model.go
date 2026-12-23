// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *DeleteAgentSessionRequest
	GetAppId() *string
	SetAppToken(v string) *DeleteAgentSessionRequest
	GetAppToken() *string
	SetEnv(v string) *DeleteAgentSessionRequest
	GetEnv() *string
	SetOpsUserCode(v string) *DeleteAgentSessionRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *DeleteAgentSessionRequest
	GetOpsUserId() *string
	SetSessionId(v string) *DeleteAgentSessionRequest
	GetSessionId() *string
	SetTenantId(v string) *DeleteAgentSessionRequest
	GetTenantId() *string
}

type DeleteAgentSessionRequest struct {
	// The application identifier. Default value: winexo.
	//
	// example:
	//
	// winexo
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// The platform application token. If provided, the operation is executed with the user identity specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The CodeAgent environment identifier. If not provided, the default CodeAgent environment is used.
	//
	// example:
	//
	// prod
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the session for which the CodeAgent sandbox resources are to be deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The tenant ID used to identify the WINNEXO tenant to which the request belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s DeleteAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *DeleteAgentSessionRequest) GetAppId() *string {
	return s.AppId
}

func (s *DeleteAgentSessionRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *DeleteAgentSessionRequest) GetEnv() *string {
	return s.Env
}

func (s *DeleteAgentSessionRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *DeleteAgentSessionRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *DeleteAgentSessionRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *DeleteAgentSessionRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *DeleteAgentSessionRequest) SetAppId(v string) *DeleteAgentSessionRequest {
	s.AppId = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetAppToken(v string) *DeleteAgentSessionRequest {
	s.AppToken = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetEnv(v string) *DeleteAgentSessionRequest {
	s.Env = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetOpsUserCode(v string) *DeleteAgentSessionRequest {
	s.OpsUserCode = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetOpsUserId(v string) *DeleteAgentSessionRequest {
	s.OpsUserId = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetSessionId(v string) *DeleteAgentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *DeleteAgentSessionRequest) SetTenantId(v string) *DeleteAgentSessionRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
