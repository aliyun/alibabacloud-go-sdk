// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResumeWorkItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ResumeWorkItemRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *ResumeWorkItemRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *ResumeWorkItemRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ResumeWorkItemRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ResumeWorkItemRequest
	GetTenantId() *string
	SetWorkItemId(v string) *ResumeWorkItemRequest
	GetWorkItemId() *string
}

type ResumeWorkItemRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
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

func (s ResumeWorkItemRequest) String() string {
	return dara.Prettify(s)
}

func (s ResumeWorkItemRequest) GoString() string {
	return s.String()
}

func (s *ResumeWorkItemRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ResumeWorkItemRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ResumeWorkItemRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ResumeWorkItemRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ResumeWorkItemRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ResumeWorkItemRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *ResumeWorkItemRequest) SetAppToken(v string) *ResumeWorkItemRequest {
	s.AppToken = &v
	return s
}

func (s *ResumeWorkItemRequest) SetCollaborationGroupId(v string) *ResumeWorkItemRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ResumeWorkItemRequest) SetOpsUserCode(v string) *ResumeWorkItemRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ResumeWorkItemRequest) SetOpsUserId(v string) *ResumeWorkItemRequest {
	s.OpsUserId = &v
	return s
}

func (s *ResumeWorkItemRequest) SetTenantId(v string) *ResumeWorkItemRequest {
	s.TenantId = &v
	return s
}

func (s *ResumeWorkItemRequest) SetWorkItemId(v string) *ResumeWorkItemRequest {
	s.WorkItemId = &v
	return s
}

func (s *ResumeWorkItemRequest) Validate() error {
	return dara.Validate(s)
}
