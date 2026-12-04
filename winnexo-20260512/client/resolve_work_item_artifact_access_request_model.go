// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveWorkItemArtifactAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ResolveWorkItemArtifactAccessRequest
	GetAppToken() *string
	SetArtifactId(v string) *ResolveWorkItemArtifactAccessRequest
	GetArtifactId() *string
	SetCollaborationGroupId(v string) *ResolveWorkItemArtifactAccessRequest
	GetCollaborationGroupId() *string
	SetOpsUserCode(v string) *ResolveWorkItemArtifactAccessRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ResolveWorkItemArtifactAccessRequest
	GetOpsUserId() *string
	SetTenantId(v string) *ResolveWorkItemArtifactAccessRequest
	GetTenantId() *string
	SetWorkItemId(v string) *ResolveWorkItemArtifactAccessRequest
	GetWorkItemId() *string
}

type ResolveWorkItemArtifactAccessRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The artifact ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	ArtifactId *string `json:"artifactId,omitempty" xml:"artifactId,omitempty"`
	// The collaboration space ID.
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

func (s ResolveWorkItemArtifactAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s ResolveWorkItemArtifactAccessRequest) GoString() string {
	return s.String()
}

func (s *ResolveWorkItemArtifactAccessRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ResolveWorkItemArtifactAccessRequest) GetArtifactId() *string {
	return s.ArtifactId
}

func (s *ResolveWorkItemArtifactAccessRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *ResolveWorkItemArtifactAccessRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ResolveWorkItemArtifactAccessRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ResolveWorkItemArtifactAccessRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ResolveWorkItemArtifactAccessRequest) GetWorkItemId() *string {
	return s.WorkItemId
}

func (s *ResolveWorkItemArtifactAccessRequest) SetAppToken(v string) *ResolveWorkItemArtifactAccessRequest {
	s.AppToken = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetArtifactId(v string) *ResolveWorkItemArtifactAccessRequest {
	s.ArtifactId = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetCollaborationGroupId(v string) *ResolveWorkItemArtifactAccessRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetOpsUserCode(v string) *ResolveWorkItemArtifactAccessRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetOpsUserId(v string) *ResolveWorkItemArtifactAccessRequest {
	s.OpsUserId = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetTenantId(v string) *ResolveWorkItemArtifactAccessRequest {
	s.TenantId = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) SetWorkItemId(v string) *ResolveWorkItemArtifactAccessRequest {
	s.WorkItemId = &v
	return s
}

func (s *ResolveWorkItemArtifactAccessRequest) Validate() error {
	return dara.Validate(s)
}
