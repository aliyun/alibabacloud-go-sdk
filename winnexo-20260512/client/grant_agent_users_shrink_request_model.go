// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantAgentUsersShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GrantAgentUsersShrinkRequest
	GetAppToken() *string
	SetExpireDate(v int64) *GrantAgentUsersShrinkRequest
	GetExpireDate() *int64
	SetOperatingObjectName(v string) *GrantAgentUsersShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *GrantAgentUsersShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GrantAgentUsersShrinkRequest
	GetOpsUserId() *string
	SetPermissionsShrink(v string) *GrantAgentUsersShrinkRequest
	GetPermissionsShrink() *string
	SetTenantId(v string) *GrantAgentUsersShrinkRequest
	GetTenantId() *string
	SetUserGroupIdsShrink(v string) *GrantAgentUsersShrinkRequest
	GetUserGroupIdsShrink() *string
	SetUserIdsShrink(v string) *GrantAgentUsersShrinkRequest
	GetUserIdsShrink() *string
}

type GrantAgentUsersShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The expiration timestamp of the authorization in milliseconds. If not specified, the authorization never expires.
	//
	// example:
	//
	// 1
	ExpireDate *int64 `json:"expireDate,omitempty" xml:"expireDate,omitempty"`
	// The name of the digital worker.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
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
	// The permission items.
	//
	// example:
	//
	// ["[]"]
	PermissionsShrink *string `json:"permissions,omitempty" xml:"permissions,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 676577544219585
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The list of user group IDs.
	//
	// example:
	//
	// ["1023"]
	UserGroupIdsShrink *string `json:"userGroupIds,omitempty" xml:"userGroupIds,omitempty"`
	// The list of user IDs to be granted access.
	//
	// example:
	//
	// ["10003"]
	UserIdsShrink *string `json:"userIds,omitempty" xml:"userIds,omitempty"`
}

func (s GrantAgentUsersShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantAgentUsersShrinkRequest) GoString() string {
	return s.String()
}

func (s *GrantAgentUsersShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GrantAgentUsersShrinkRequest) GetExpireDate() *int64 {
	return s.ExpireDate
}

func (s *GrantAgentUsersShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *GrantAgentUsersShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GrantAgentUsersShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GrantAgentUsersShrinkRequest) GetPermissionsShrink() *string {
	return s.PermissionsShrink
}

func (s *GrantAgentUsersShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GrantAgentUsersShrinkRequest) GetUserGroupIdsShrink() *string {
	return s.UserGroupIdsShrink
}

func (s *GrantAgentUsersShrinkRequest) GetUserIdsShrink() *string {
	return s.UserIdsShrink
}

func (s *GrantAgentUsersShrinkRequest) SetAppToken(v string) *GrantAgentUsersShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetExpireDate(v int64) *GrantAgentUsersShrinkRequest {
	s.ExpireDate = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetOperatingObjectName(v string) *GrantAgentUsersShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetOpsUserCode(v string) *GrantAgentUsersShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetOpsUserId(v string) *GrantAgentUsersShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetPermissionsShrink(v string) *GrantAgentUsersShrinkRequest {
	s.PermissionsShrink = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetTenantId(v string) *GrantAgentUsersShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetUserGroupIdsShrink(v string) *GrantAgentUsersShrinkRequest {
	s.UserGroupIdsShrink = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) SetUserIdsShrink(v string) *GrantAgentUsersShrinkRequest {
	s.UserIdsShrink = &v
	return s
}

func (s *GrantAgentUsersShrinkRequest) Validate() error {
	return dara.Validate(s)
}
