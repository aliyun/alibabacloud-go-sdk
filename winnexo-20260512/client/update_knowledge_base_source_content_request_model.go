// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseSourceContentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetAppToken() *string
	SetContent(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetContent() *string
	SetForceSync(v bool) *UpdateKnowledgeBaseSourceContentRequest
	GetForceSync() *bool
	SetOpsUserCode(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetOpsUserId() *string
	SetSourceId(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetSourceId() *string
	SetTenantId(v string) *UpdateKnowledgeBaseSourceContentRequest
	GetTenantId() *string
}

type UpdateKnowledgeBaseSourceContentRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether the operation is successful. A value of true indicates success.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sample content
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// Specifies whether to force synchronous processing.
	//
	// example:
	//
	// false
	ForceSync *bool `json:"forceSync,omitempty" xml:"forceSync,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The source ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateKnowledgeBaseSourceContentRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseSourceContentRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetContent() *string {
	return s.Content
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetForceSync() *bool {
	return s.ForceSync
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *UpdateKnowledgeBaseSourceContentRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetAppToken(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetContent(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.Content = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetForceSync(v bool) *UpdateKnowledgeBaseSourceContentRequest {
	s.ForceSync = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetOpsUserCode(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetOpsUserId(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetSourceId(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.SourceId = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) SetTenantId(v string) *UpdateKnowledgeBaseSourceContentRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateKnowledgeBaseSourceContentRequest) Validate() error {
	return dara.Validate(s)
}
