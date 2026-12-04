// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseSmartIndexConfigurationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest
	GetAppToken() *string
	SetDirectoryId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest
	GetTenantId() *string
}

type GetKnowledgeBaseSmartIndexConfigurationRequest struct {
	// The platform application credential. Pass this parameter when using the application proxy mode, and specify the operator by using opsUserId or opsUserCode based on the application configuration. Do not use real credentials in logs or public examples.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The business ID of the root directory for the standard enterprise knowledge base of the current tenant. You can obtain this ID from the creation response of CreateTenantDirectory. Do not use the internal primary key of the directory, or the IDs of personal spaces, group knowledge bases, subdirectories, or special knowledge bases.
	//
	// This parameter is required.
	//
	// example:
	//
	// kb-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The unique code of the proxied user within the tenant. Use this parameter only when the identity mapping mode of the application credential is source_uid. You cannot use this parameter to bypass tenant or knowledge base permission verification.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the proxied WINNEXO platform user. Use this parameter only when the identity mapping mode of the application credential is winnexo_uid. You cannot use this parameter to bypass tenant or knowledge base permission verification.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. This parameter is used for tenant routing in public requests, and the server-side authentication chain verifies access permissions. You cannot use this parameter to access unauthorized tenants.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationRequest) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) SetAppToken(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest {
	s.AppToken = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) SetDirectoryId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest {
	s.DirectoryId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) SetOpsUserCode(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) SetOpsUserId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) SetTenantId(v string) *GetKnowledgeBaseSmartIndexConfigurationRequest {
	s.TenantId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationRequest) Validate() error {
	return dara.Validate(s)
}
