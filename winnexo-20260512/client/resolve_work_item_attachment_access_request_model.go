// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveWorkItemAttachmentAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ResolveWorkItemAttachmentAccessRequest
	GetAppToken() *string
	SetAttachmentId(v string) *ResolveWorkItemAttachmentAccessRequest
	GetAttachmentId() *string
	SetCollaborationGroupId(v string) *ResolveWorkItemAttachmentAccessRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *ResolveWorkItemAttachmentAccessRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ResolveWorkItemAttachmentAccessRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ResolveWorkItemAttachmentAccessRequest
	GetTenantId() *string
	SetWorkItemId(v string) *ResolveWorkItemAttachmentAccessRequest
	GetWorkItemId() *string
}

type ResolveWorkItemAttachmentAccessRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The attachment ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	AttachmentId *string `json:"attachmentId,omitempty" xml:"attachmentId,omitempty"`
	// The collaboration workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// group_example
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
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
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The work item ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// wi_example
	WorkItemId *string `json:"workItemId,omitempty" xml:"workItemId,omitempty"`
}

func (s ResolveWorkItemAttachmentAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s ResolveWorkItemAttachmentAccessRequest) GoString() string {
	return s.String()
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetAttachmentId() *string {
	return s.AttachmentId
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ResolveWorkItemAttachmentAccessRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetAppToken(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.AppToken = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetAttachmentId(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.AttachmentId = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetCollaborationGroupId(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetOpsUserCode(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetOpsUserId(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.OpsUserId = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetTenantId(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.TenantId = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) SetWorkItemId(v string) *ResolveWorkItemAttachmentAccessRequest {
	s.WorkItemId = &v
	return s
}

func (s *ResolveWorkItemAttachmentAccessRequest) Validate() error {
	return dara.Validate(s)
}
