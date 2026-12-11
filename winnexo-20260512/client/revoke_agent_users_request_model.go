// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevokeAgentUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RevokeAgentUsersRequest
	GetAppToken() *string
	SetOperatingObjectName(v string) *RevokeAgentUsersRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *RevokeAgentUsersRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RevokeAgentUsersRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RevokeAgentUsersRequest
	GetTenantId() *string
	SetUserGroupIds(v []*string) *RevokeAgentUsersRequest
	GetUserGroupIds() []*string
	SetUserIds(v []*string) *RevokeAgentUsersRequest
	GetUserIds() []*string
}

type RevokeAgentUsersRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The name of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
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
	// The list of user group IDs whose permissions are to be revoked. Each ID is a 16-character hexadecimal string.
	//
	// example:
	//
	// ["string_value"]
	UserGroupIds []*string `json:"userGroupIds,omitempty" xml:"userGroupIds,omitempty" type:"Repeated"`
	// The list of user IDs whose permissions are to be revoked.
	//
	// example:
	//
	// ["1"]
	UserIds []*string `json:"userIds,omitempty" xml:"userIds,omitempty" type:"Repeated"`
}

func (s RevokeAgentUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s RevokeAgentUsersRequest) GoString() string {
	return s.String()
}

func (s *RevokeAgentUsersRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RevokeAgentUsersRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *RevokeAgentUsersRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RevokeAgentUsersRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RevokeAgentUsersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RevokeAgentUsersRequest) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *RevokeAgentUsersRequest) GetUserIds() []*string {
	return s.UserIds
}

func (s *RevokeAgentUsersRequest) SetAppToken(v string) *RevokeAgentUsersRequest {
	s.AppToken = &v
	return s
}

func (s *RevokeAgentUsersRequest) SetOperatingObjectName(v string) *RevokeAgentUsersRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *RevokeAgentUsersRequest) SetOpsUserCode(v string) *RevokeAgentUsersRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RevokeAgentUsersRequest) SetOpsUserId(v string) *RevokeAgentUsersRequest {
	s.OpsUserId = &v
	return s
}

func (s *RevokeAgentUsersRequest) SetTenantId(v string) *RevokeAgentUsersRequest {
	s.TenantId = &v
	return s
}

func (s *RevokeAgentUsersRequest) SetUserGroupIds(v []*string) *RevokeAgentUsersRequest {
	s.UserGroupIds = v
	return s
}

func (s *RevokeAgentUsersRequest) SetUserIds(v []*string) *RevokeAgentUsersRequest {
	s.UserIds = v
	return s
}

func (s *RevokeAgentUsersRequest) Validate() error {
	return dara.Validate(s)
}
