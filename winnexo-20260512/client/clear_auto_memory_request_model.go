// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearAutoMemoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ClearAutoMemoryRequest
	GetAppToken() *string
	SetGroupId(v string) *ClearAutoMemoryRequest
	GetGroupId() *string
	SetOpsUserCode(v string) *ClearAutoMemoryRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ClearAutoMemoryRequest
	GetOpsUserId() *string
	SetOwnerType(v string) *ClearAutoMemoryRequest
	GetOwnerType() *string
	SetTenantId(v string) *ClearAutoMemoryRequest
	GetTenantId() *string
	SetType(v string) *ClearAutoMemoryRequest
	GetType() *string
}

type ClearAutoMemoryRequest struct {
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
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The owner type. A value of user indicates the personal memory of the authenticated user. A value of group indicates the memory of a specified collaboration workspace.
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
	// The type of memory to clear. Valid values: user, feedback, reference, project, and all. A value of all does not clear manual memory.
	//
	// This parameter is required.
	//
	// example:
	//
	// project
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ClearAutoMemoryRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearAutoMemoryRequest) GoString() string {
	return s.String()
}

func (s *ClearAutoMemoryRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ClearAutoMemoryRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *ClearAutoMemoryRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ClearAutoMemoryRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ClearAutoMemoryRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *ClearAutoMemoryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ClearAutoMemoryRequest) GetType() *string {
	return s.Type
}

func (s *ClearAutoMemoryRequest) SetAppToken(v string) *ClearAutoMemoryRequest {
	s.AppToken = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetGroupId(v string) *ClearAutoMemoryRequest {
	s.GroupId = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetOpsUserCode(v string) *ClearAutoMemoryRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetOpsUserId(v string) *ClearAutoMemoryRequest {
	s.OpsUserId = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetOwnerType(v string) *ClearAutoMemoryRequest {
	s.OwnerType = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetTenantId(v string) *ClearAutoMemoryRequest {
	s.TenantId = &v
	return s
}

func (s *ClearAutoMemoryRequest) SetType(v string) *ClearAutoMemoryRequest {
	s.Type = &v
	return s
}

func (s *ClearAutoMemoryRequest) Validate() error {
	return dara.Validate(s)
}
