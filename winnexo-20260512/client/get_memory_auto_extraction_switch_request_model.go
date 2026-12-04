// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMemoryAutoExtractionSwitchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetMemoryAutoExtractionSwitchRequest
	GetAppToken() *string
	SetGroupId(v string) *GetMemoryAutoExtractionSwitchRequest
	GetGroupId() *string
	SetOpsUserCode(v string) *GetMemoryAutoExtractionSwitchRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetMemoryAutoExtractionSwitchRequest
	GetOpsUserId() *string
	SetOwnerType(v string) *GetMemoryAutoExtractionSwitchRequest
	GetOwnerType() *string
	SetTenantId(v string) *GetMemoryAutoExtractionSwitchRequest
	GetTenantId() *string
}

type GetMemoryAutoExtractionSwitchRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration workspace. This parameter is required when ownerType is set to group.
	//
	// example:
	//
	// cg_12345
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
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
	// The owner type. A value of user indicates the personal memory of the authenticated user, and a value of group indicates the memory of the specified collaboration workspace.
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

func (s GetMemoryAutoExtractionSwitchRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMemoryAutoExtractionSwitchRequest) GoString() string {
	return s.String()
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *GetMemoryAutoExtractionSwitchRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetAppToken(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.AppToken = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetGroupId(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.GroupId = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetOpsUserCode(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetOpsUserId(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetOwnerType(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.OwnerType = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) SetTenantId(v string) *GetMemoryAutoExtractionSwitchRequest {
	s.TenantId = &v
	return s
}

func (s *GetMemoryAutoExtractionSwitchRequest) Validate() error {
	return dara.Validate(s)
}
