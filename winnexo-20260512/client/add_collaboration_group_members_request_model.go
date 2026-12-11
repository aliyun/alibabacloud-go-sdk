// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupMembersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *AddCollaborationGroupMembersRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *AddCollaborationGroupMembersRequest
	GetCollaborationGroupId() *string
	SetMemberUserIds(v []*string) *AddCollaborationGroupMembersRequest
	GetMemberUserIds() []*string
	SetOpsUserCode(v string) *AddCollaborationGroupMembersRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *AddCollaborationGroupMembersRequest
	GetOpsUserId() *string
	SetTenantId(v string) *AddCollaborationGroupMembersRequest
	GetTenantId() *string
}

type AddCollaborationGroupMembersRequest struct {
	// The platform application token issued by the console. When using the application proxy identity, specify the proxied user by using opsUserId or opsUserCode based on the application configuration.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration workspace, such as cg_123456.
	//
	// This parameter is required.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The platform user IDs of real members. You can specify 1 to 1,000 IDs in a single request.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["10101","10102"]
	MemberUserIds []*string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty" type:"Repeated"`
	// The user code of the proxied user in the tenant. This parameter is used only when the application is configured to proxy by external user code.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. This parameter is used only when the application is configured to proxy by platform user ID.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, the valid tenant is resolved based on the existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s AddCollaborationGroupMembersRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupMembersRequest) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupMembersRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *AddCollaborationGroupMembersRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *AddCollaborationGroupMembersRequest) GetMemberUserIds() []*string {
	return s.MemberUserIds
}

func (s *AddCollaborationGroupMembersRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *AddCollaborationGroupMembersRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *AddCollaborationGroupMembersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *AddCollaborationGroupMembersRequest) SetAppToken(v string) *AddCollaborationGroupMembersRequest {
	s.AppToken = &v
	return s
}

func (s *AddCollaborationGroupMembersRequest) SetCollaborationGroupId(v string) *AddCollaborationGroupMembersRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *AddCollaborationGroupMembersRequest) SetMemberUserIds(v []*string) *AddCollaborationGroupMembersRequest {
	s.MemberUserIds = v
	return s
}

func (s *AddCollaborationGroupMembersRequest) SetOpsUserCode(v string) *AddCollaborationGroupMembersRequest {
	s.OpsUserCode = &v
	return s
}

func (s *AddCollaborationGroupMembersRequest) SetOpsUserId(v string) *AddCollaborationGroupMembersRequest {
	s.OpsUserId = &v
	return s
}

func (s *AddCollaborationGroupMembersRequest) SetTenantId(v string) *AddCollaborationGroupMembersRequest {
	s.TenantId = &v
	return s
}

func (s *AddCollaborationGroupMembersRequest) Validate() error {
	return dara.Validate(s)
}
