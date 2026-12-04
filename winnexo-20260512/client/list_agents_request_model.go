// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAgentsRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAgentsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListAgentsRequest
	GetTenantId() *string
}

type ListAgentsRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The code of the proxy user, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the proxy user, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If this parameter is not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAgentsRequest) SetAppToken(v string) *ListAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListAgentsRequest) SetOpsUserCode(v string) *ListAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAgentsRequest) SetOpsUserId(v string) *ListAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAgentsRequest) SetTenantId(v string) *ListAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListAgentsRequest) Validate() error {
	return dara.Validate(s)
}
