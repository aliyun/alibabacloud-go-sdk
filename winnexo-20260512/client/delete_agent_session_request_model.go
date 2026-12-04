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
	// CodeAgent 应用标识；不传时默认为 winexo
	//
	// example:
	//
	// winexo
	AppId *string `json:"appId,omitempty" xml:"appId,omitempty"`
	// 平台应用 Token（控制台签发）。传入后将以 opsUserId 或 opsUserCode 指定的用户身份执行
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// CodeAgent 运行环境标识；不传时由后端读取 CodeAgent 默认环境
	//
	// example:
	//
	// prod
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
	// 代理用户标识值，与应用凭证配置的标识对应（winnexo_uid、source_uid 或用户属性编码）；与 opsUserId 任选其一传递，同时传递时以 opsUserId 为准
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// 代理用户标识值，与应用凭证配置的标识对应（winnexo_uid、source_uid 或用户属性编码）；与 opsUserCode 任选其一传递，同时传递时以 opsUserId 为准
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// 要删除沙箱资源的 CodeAgent Session ID
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// 租户ID，公共参数，缺省时使用调用方默认租户；后端固定使用鉴权身份中的租户，调用方不能跨租户删除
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
