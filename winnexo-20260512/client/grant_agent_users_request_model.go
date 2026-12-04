// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGrantAgentUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GrantAgentUsersRequest
	GetAppToken() *string
	SetExpireDate(v int64) *GrantAgentUsersRequest
	GetExpireDate() *int64
	SetOperatingObjectName(v string) *GrantAgentUsersRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *GrantAgentUsersRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GrantAgentUsersRequest
	GetOpsUserId() *string
	SetPermissions(v []*string) *GrantAgentUsersRequest
	GetPermissions() []*string
	SetTenantId(v string) *GrantAgentUsersRequest
	GetTenantId() *string
	SetUserGroupIds(v []*string) *GrantAgentUsersRequest
	GetUserGroupIds() []*string
	SetUserIds(v []*string) *GrantAgentUsersRequest
	GetUserIds() []*string
}

type GrantAgentUsersRequest struct {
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
	Permissions []*string `json:"permissions,omitempty" xml:"permissions,omitempty" type:"Repeated"`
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
	UserGroupIds []*string `json:"userGroupIds,omitempty" xml:"userGroupIds,omitempty" type:"Repeated"`
	// The list of user IDs to be granted access.
	//
	// example:
	//
	// ["10003"]
	UserIds []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s GrantAgentUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s GrantAgentUsersRequest) GoString() string {
	return s.String()
}

func (s *GrantAgentUsersRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GrantAgentUsersRequest) GetExpireDate() *int64 {
	return s.ExpireDate
}

func (s *GrantAgentUsersRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *GrantAgentUsersRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GrantAgentUsersRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GrantAgentUsersRequest) GetPermissions() []*string {
	return s.Permissions
}

func (s *GrantAgentUsersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GrantAgentUsersRequest) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *GrantAgentUsersRequest) GetUserIds() []*string {
	return s.UserIds
}

func (s *GrantAgentUsersRequest) SetAppToken(v string) *GrantAgentUsersRequest {
	s.AppToken = &v
	return s
}

func (s *GrantAgentUsersRequest) SetExpireDate(v int64) *GrantAgentUsersRequest {
	s.ExpireDate = &v
	return s
}

func (s *GrantAgentUsersRequest) SetOperatingObjectName(v string) *GrantAgentUsersRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *GrantAgentUsersRequest) SetOpsUserCode(v string) *GrantAgentUsersRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GrantAgentUsersRequest) SetOpsUserId(v string) *GrantAgentUsersRequest {
	s.OpsUserId = &v
	return s
}

func (s *GrantAgentUsersRequest) SetPermissions(v []*string) *GrantAgentUsersRequest {
	s.Permissions = v
	return s
}

func (s *GrantAgentUsersRequest) SetTenantId(v string) *GrantAgentUsersRequest {
	s.TenantId = &v
	return s
}

func (s *GrantAgentUsersRequest) SetUserGroupIds(v []*string) *GrantAgentUsersRequest {
	s.UserGroupIds = v
	return s
}

func (s *GrantAgentUsersRequest) SetUserIds(v []*string) *GrantAgentUsersRequest {
	s.UserIds = v
	return s
}

func (s *GrantAgentUsersRequest) Validate() error {
	return dara.Validate(s)
}
