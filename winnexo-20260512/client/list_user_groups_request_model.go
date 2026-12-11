// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ListUserGroupsRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *ListUserGroupsRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ListUserGroupsRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ListUserGroupsRequest
	GetTenantId() *string
}

type ListUserGroupsRequest struct {
	// The platform application token issued by the console. If you specify this parameter, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The identifier value of the proxy user. This value corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. You can specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user. This value corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. You can specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The tenant ID. This is a common parameter. If you use winnexo-cli, explicitly pass this parameter by using `--tenant-id`.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListUserGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserGroupsRequest) GoString() string {
	return s.String()
}

func (s *ListUserGroupsRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ListUserGroupsRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ListUserGroupsRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ListUserGroupsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListUserGroupsRequest) SetAppToken(v string) *ListUserGroupsRequest {
	s.AppToken = &v
	return s
}

func (s *ListUserGroupsRequest) SetOpsUserCode(v string) *ListUserGroupsRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ListUserGroupsRequest) SetOpsUserId(v string) *ListUserGroupsRequest {
	s.OpsUserId = &v
	return s
}

func (s *ListUserGroupsRequest) SetTenantId(v string) *ListUserGroupsRequest {
	s.TenantId = &v
	return s
}

func (s *ListUserGroupsRequest) Validate() error {
	return dara.Validate(s)
}
