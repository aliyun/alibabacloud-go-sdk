// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupMembersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RemoveCollaborationGroupMembersRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersRequest
	GetCollaborationGroupId() *string
	SetMemberUserIds(v []*string) *RemoveCollaborationGroupMembersRequest
	GetMemberUserIds() []*string
	SetOpsUserCode(v string) *RemoveCollaborationGroupMembersRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RemoveCollaborationGroupMembersRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RemoveCollaborationGroupMembersRequest
	GetTenantId() *string
}

type RemoveCollaborationGroupMembersRequest struct {
	// The platform application token issued by the console. When using an application proxy identity, specify the proxied user by using opsUserId or opsUserCode based on the application configuration.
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
	// The platform user IDs of the human members. You can specify 1 to 1,000 IDs per request.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["10101","10102"]
	MemberUserIds []*string `json:"memberUserIds,omitempty" xml:"memberUserIds,omitempty" type:"Repeated"`
	// The user code of the proxied user within the tenant. This parameter is used only when the application is configured to use the external user code proxy.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The WinNexo platform user ID of the proxied user. This parameter is used only when the application is configured to use the platform user ID proxy.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. The caller must have access permissions for the target tenant. If this parameter is omitted, a valid tenant is resolved based on existing identity rules.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RemoveCollaborationGroupMembersRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupMembersRequest) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupMembersRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RemoveCollaborationGroupMembersRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *RemoveCollaborationGroupMembersRequest) GetMemberUserIds() []*string {
	return s.MemberUserIds
}

func (s *RemoveCollaborationGroupMembersRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RemoveCollaborationGroupMembersRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RemoveCollaborationGroupMembersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveCollaborationGroupMembersRequest) SetAppToken(v string) *RemoveCollaborationGroupMembersRequest {
	s.AppToken = &v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) SetCollaborationGroupId(v string) *RemoveCollaborationGroupMembersRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) SetMemberUserIds(v []*string) *RemoveCollaborationGroupMembersRequest {
	s.MemberUserIds = v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) SetOpsUserCode(v string) *RemoveCollaborationGroupMembersRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) SetOpsUserId(v string) *RemoveCollaborationGroupMembersRequest {
	s.OpsUserId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) SetTenantId(v string) *RemoveCollaborationGroupMembersRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveCollaborationGroupMembersRequest) Validate() error {
	return dara.Validate(s)
}
