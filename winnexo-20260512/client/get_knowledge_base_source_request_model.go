// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetKnowledgeBaseSourceRequest
	GetAppToken() *string
	SetOpsUserCode(v string) *GetKnowledgeBaseSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetKnowledgeBaseSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *GetKnowledgeBaseSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *GetKnowledgeBaseSourceRequest
	GetTenantId() *string
}

type GetKnowledgeBaseSourceRequest struct {
	// The platform application token (issued by the console). If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The proxy user code (unique within the tenant). This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID (WINNEXO platform user ID). This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The unique identifier on the business system side, which is the business ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 676577544219585
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetKnowledgeBaseSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSourceRequest) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetKnowledgeBaseSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetKnowledgeBaseSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetKnowledgeBaseSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *GetKnowledgeBaseSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetKnowledgeBaseSourceRequest) SetAppToken(v string) *GetKnowledgeBaseSourceRequest {
	s.AppToken = &v
	return s
}

func (s *GetKnowledgeBaseSourceRequest) SetOpsUserCode(v string) *GetKnowledgeBaseSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetKnowledgeBaseSourceRequest) SetOpsUserId(v string) *GetKnowledgeBaseSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetKnowledgeBaseSourceRequest) SetSourceId(v string) *GetKnowledgeBaseSourceRequest {
	s.SourceId = &v
	return s
}

func (s *GetKnowledgeBaseSourceRequest) SetTenantId(v string) *GetKnowledgeBaseSourceRequest {
	s.TenantId = &v
	return s
}

func (s *GetKnowledgeBaseSourceRequest) Validate() error {
	return dara.Validate(s)
}
