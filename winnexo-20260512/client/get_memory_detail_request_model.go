// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMemoryDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetMemoryDetailRequest
	GetAppToken() *string
	SetGroupId(v string) *GetMemoryDetailRequest
	GetGroupId() *string
	SetOpsUserCode(v string) *GetMemoryDetailRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetMemoryDetailRequest
	GetOpsUserId() *string
	SetOwnerType(v string) *GetMemoryDetailRequest
	GetOwnerType() *string
	SetTenantId(v string) *GetMemoryDetailRequest
	GetTenantId() *string
}

type GetMemoryDetailRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The collaboration workspace ID. This parameter is required when ownerType is set to group.
	//
	// example:
	//
	// cg_12345
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The owner type. A value of user indicates personal memories of the authenticated user, and a value of group indicates memories of a specified collaboration workspace.
	//
	// example:
	//
	// group
	OwnerType *string `json:"ownerType,omitempty" xml:"ownerType,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10001
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetMemoryDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryDetailRequest) GoString() string {
	return s.String()
}

func (s *GetMemoryDetailRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetMemoryDetailRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *GetMemoryDetailRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetMemoryDetailRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetMemoryDetailRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *GetMemoryDetailRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetMemoryDetailRequest) SetAppToken(v string) *GetMemoryDetailRequest {
	s.AppToken = &v
	return s
}

func (s *GetMemoryDetailRequest) SetGroupId(v string) *GetMemoryDetailRequest {
	s.GroupId = &v
	return s
}

func (s *GetMemoryDetailRequest) SetOpsUserCode(v string) *GetMemoryDetailRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetMemoryDetailRequest) SetOpsUserId(v string) *GetMemoryDetailRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetMemoryDetailRequest) SetOwnerType(v string) *GetMemoryDetailRequest {
	s.OwnerType = &v
	return s
}

func (s *GetMemoryDetailRequest) SetTenantId(v string) *GetMemoryDetailRequest {
	s.TenantId = &v
	return s
}

func (s *GetMemoryDetailRequest) Validate() error {
	return dara.Validate(s)
}
