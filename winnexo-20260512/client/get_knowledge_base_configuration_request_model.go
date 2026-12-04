// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseConfigurationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetKnowledgeBaseConfigurationRequest
	GetAppToken() *string
	SetDirectoryId(v string) *GetKnowledgeBaseConfigurationRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *GetKnowledgeBaseConfigurationRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetKnowledgeBaseConfigurationRequest
	GetOpsUserId() *string
	SetTenantId(v string) *GetKnowledgeBaseConfigurationRequest
	GetTenantId() *string
}

type GetKnowledgeBaseConfigurationRequest struct {
	// The platform application credential. Pass this parameter when using the application proxy mode, and specify the operator by using opsUserId or opsUserCode based on the application configuration. Do not use real credentials in logs or public examples.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The business ID of the root directory for the standard enterprise knowledge base of the current tenant. You can obtain this ID from the response of the CreateTenantDirectory operation. Do not use the internal primary key of the directory, or the IDs of personal spaces, group knowledge bases, subdirectories, or special knowledge bases.
	//
	// This parameter is required.
	//
	// example:
	//
	// kb-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The unique code of the proxied user within the tenant. This parameter is used only when the identity mapping mode of the application credential is source_uid. You cannot use this parameter to bypass tenant or knowledge base permission verification.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the proxied WINNEXO platform user. This parameter is used only when the identity mapping mode of the application credential is winnexo_uid. You cannot use this parameter to bypass tenant or knowledge base permission verification.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the target tenant. This parameter is used for tenant routing in public requests. The server-side authentication chain verifies access permissions. You cannot use this parameter to access unauthorized tenants.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetKnowledgeBaseConfigurationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseConfigurationRequest) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseConfigurationRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetKnowledgeBaseConfigurationRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetKnowledgeBaseConfigurationRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetKnowledgeBaseConfigurationRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetKnowledgeBaseConfigurationRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetKnowledgeBaseConfigurationRequest) SetAppToken(v string) *GetKnowledgeBaseConfigurationRequest {
	s.AppToken = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationRequest) SetDirectoryId(v string) *GetKnowledgeBaseConfigurationRequest {
	s.DirectoryId = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationRequest) SetOpsUserCode(v string) *GetKnowledgeBaseConfigurationRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationRequest) SetOpsUserId(v string) *GetKnowledgeBaseConfigurationRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationRequest) SetTenantId(v string) *GetKnowledgeBaseConfigurationRequest {
	s.TenantId = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationRequest) Validate() error {
	return dara.Validate(s)
}
