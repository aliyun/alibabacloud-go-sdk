// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryKnowledgeBaseFailedSourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *RetryKnowledgeBaseFailedSourcesRequest
	GetAppToken() *string
	SetDirectoryId(v string) *RetryKnowledgeBaseFailedSourcesRequest
	GetDirectoryId() *string
	SetOpsUserCode(v string) *RetryKnowledgeBaseFailedSourcesRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *RetryKnowledgeBaseFailedSourcesRequest
	GetOpsUserId() *string
	SetTenantId(v string) *RetryKnowledgeBaseFailedSourcesRequest
	GetTenantId() *string
}

type RetryKnowledgeBaseFailedSourcesRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the enterprise knowledge base directory. Failed resources in subdirectories are recursively included.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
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
	// The tenant ID. This is a common parameter and is explicitly passed by winnexo-cli through --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RetryKnowledgeBaseFailedSourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryKnowledgeBaseFailedSourcesRequest) GoString() string {
	return s.String()
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) SetAppToken(v string) *RetryKnowledgeBaseFailedSourcesRequest {
	s.AppToken = &v
	return s
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) SetDirectoryId(v string) *RetryKnowledgeBaseFailedSourcesRequest {
	s.DirectoryId = &v
	return s
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) SetOpsUserCode(v string) *RetryKnowledgeBaseFailedSourcesRequest {
	s.OpsUserCode = &v
	return s
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) SetOpsUserId(v string) *RetryKnowledgeBaseFailedSourcesRequest {
	s.OpsUserId = &v
	return s
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) SetTenantId(v string) *RetryKnowledgeBaseFailedSourcesRequest {
	s.TenantId = &v
	return s
}

func (s *RetryKnowledgeBaseFailedSourcesRequest) Validate() error {
	return dara.Validate(s)
}
