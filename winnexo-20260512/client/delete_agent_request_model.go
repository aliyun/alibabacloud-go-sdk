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
	// 数字员工 ID，使用十进制字符串
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// 平台应用 Token（控制台签发）。传入后将以 opsUserId 或 opsUserCode 指定的用户身份执行
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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
	// 租户ID，公共参数，缺省时使用调用方默认租户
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
