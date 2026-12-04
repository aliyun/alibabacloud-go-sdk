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
	// The platform application token issued by the console. If you specify this parameter, the operation is performed as the user specified by opsUserId or opsUserCode.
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
	// The tenant ID. This is a common parameter. You can explicitly pass this parameter by using the `--tenant-id` option in winnexo-cli.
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
