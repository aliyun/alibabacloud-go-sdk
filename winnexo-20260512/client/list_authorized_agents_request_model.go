// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuthorizedAgentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListAuthorizedAgentsRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListAuthorizedAgentsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListAuthorizedAgentsRequest
	GetOpsUserId() *string
	SetPermission(v string) *ListAuthorizedAgentsRequest
	GetPermission() *string
	SetTargetUserId(v int64) *ListAuthorizedAgentsRequest
	GetTargetUserId() *int64
	SetTenantId(v string) *ListAuthorizedAgentsRequest
	GetTenantId() *string
}

type ListAuthorizedAgentsRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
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
	// The user ID of the person in charge.
	//
	// example:
	//
	// USE
	Permission *string `json:"permission,omitempty" xml:"permission,omitempty"`
	// The target user ID.
	//
	// example:
	//
	// 1
	TargetUserId *int64 `json:"targetUserId,omitempty" xml:"targetUserId,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAuthorizedAgentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedAgentsRequest) GoString() string {
	return s.String()
}

func (s *ListAuthorizedAgentsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListAuthorizedAgentsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListAuthorizedAgentsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListAuthorizedAgentsRequest) GetPermission() *string {
	return s.Permission
}

func (s *ListAuthorizedAgentsRequest) GetTargetUserId() *int64 {
	return s.TargetUserId
}

func (s *ListAuthorizedAgentsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAuthorizedAgentsRequest) SetAppToken(v string) *ListAuthorizedAgentsRequest {
	s.AppToken = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) SetOpsUserCode(v string) *ListAuthorizedAgentsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) SetOpsUserId(v string) *ListAuthorizedAgentsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) SetPermission(v string) *ListAuthorizedAgentsRequest {
	s.Permission = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) SetTargetUserId(v int64) *ListAuthorizedAgentsRequest {
	s.TargetUserId = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) SetTenantId(v string) *ListAuthorizedAgentsRequest {
	s.TenantId = &v
	return s
}

func (s *ListAuthorizedAgentsRequest) Validate() error {
	return dara.Validate(s)
}
