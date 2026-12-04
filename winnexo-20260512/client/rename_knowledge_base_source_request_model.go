// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenameKnowledgeBaseSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RenameKnowledgeBaseSourceRequest
	GetAppToken() *string
	SetNewName(v string) *RenameKnowledgeBaseSourceRequest
	GetNewName() *string
	SetOpsUserCode(v string) *RenameKnowledgeBaseSourceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RenameKnowledgeBaseSourceRequest
	GetOpsUserId() *string
	SetSourceId(v string) *RenameKnowledgeBaseSourceRequest
	GetSourceId() *string
	SetTenantId(v string) *RenameKnowledgeBaseSourceRequest
	GetTenantId() *string
}

type RenameKnowledgeBaseSourceRequest struct {
	// The platform application token issued by the console. If provided, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The new name of the data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	NewName *string `json:"newName,omitempty" xml:"newName,omitempty"`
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
	// The data source ID, which is unique within the tenant.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter and is explicitly passed by winnexo-cli through --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RenameKnowledgeBaseSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s RenameKnowledgeBaseSourceRequest) GoString() string {
	return s.String()
}

func (s *RenameKnowledgeBaseSourceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RenameKnowledgeBaseSourceRequest) GetNewName() *string {
	return s.NewName
}

func (s *RenameKnowledgeBaseSourceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RenameKnowledgeBaseSourceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RenameKnowledgeBaseSourceRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *RenameKnowledgeBaseSourceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RenameKnowledgeBaseSourceRequest) SetAppToken(v string) *RenameKnowledgeBaseSourceRequest {
	s.AppToken = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) SetNewName(v string) *RenameKnowledgeBaseSourceRequest {
	s.NewName = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) SetOpsUserCode(v string) *RenameKnowledgeBaseSourceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) SetOpsUserId(v string) *RenameKnowledgeBaseSourceRequest {
	s.OpsUserId = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) SetSourceId(v string) *RenameKnowledgeBaseSourceRequest {
	s.SourceId = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) SetTenantId(v string) *RenameKnowledgeBaseSourceRequest {
	s.TenantId = &v
	return s
}

func (s *RenameKnowledgeBaseSourceRequest) Validate() error {
	return dara.Validate(s)
}
