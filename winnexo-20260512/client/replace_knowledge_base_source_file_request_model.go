// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceKnowledgeBaseSourceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetAppToken() *string
	SetFileName(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetFileName() *string
	SetFilePath(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetFilePath() *string
	SetFilePublicUrl(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetFilePublicUrl() *string
	SetFileRecordId(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetFileRecordId() *string
	SetForceSync(v bool) *ReplaceKnowledgeBaseSourceFileRequest
	GetForceSync() *bool
	SetOpsUserCode(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetOpsUserId() *string
	SetSourceId(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetSourceId() *string
	SetTenantId(v string) *ReplaceKnowledgeBaseSourceFileRequest
	GetTenantId() *string
}

type ReplaceKnowledgeBaseSourceFileRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The new file name. This parameter is optional. If it is not specified or is an empty string, the original file name is retained.
	//
	// example:
	//
	// example.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The OSS persistence address of the replacement file.
	//
	// This parameter is required.
	//
	// example:
	//
	// string_value
	FilePath *string `json:"filePath,omitempty" xml:"filePath,omitempty"`
	// The public access URL of the new file, which may contain a temporary signature.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/winnexo/resource
	FilePublicUrl *string `json:"filePublicUrl,omitempty" xml:"filePublicUrl,omitempty"`
	// The ID of the replacement file record.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleFileRecordId
	FileRecordId *string `json:"fileRecordId,omitempty" xml:"fileRecordId,omitempty"`
	// Specifies whether to synchronously wait for the re-parsing to complete. Default value: false, which indicates that the task is enqueued asynchronously.
	//
	// example:
	//
	// false
	ForceSync *bool `json:"forceSync,omitempty" xml:"forceSync,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The ID of the FILE data source to be replaced in the enterprise knowledge base.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleSourceId
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter. Pass it explicitly by using --tenant-id in winnexo-cli.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ReplaceKnowledgeBaseSourceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseSourceFileRequest) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetFilePublicUrl() *string {
	return s.FilePublicUrl
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetFileRecordId() *string {
	return s.FileRecordId
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetForceSync() *bool {
	return s.ForceSync
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetAppToken(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.AppToken = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetFileName(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.FileName = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetFilePath(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.FilePath = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetFilePublicUrl(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.FilePublicUrl = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetFileRecordId(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.FileRecordId = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetForceSync(v bool) *ReplaceKnowledgeBaseSourceFileRequest {
	s.ForceSync = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetOpsUserCode(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetOpsUserId(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetSourceId(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.SourceId = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) SetTenantId(v string) *ReplaceKnowledgeBaseSourceFileRequest {
	s.TenantId = &v
	return s
}

func (s *ReplaceKnowledgeBaseSourceFileRequest) Validate() error {
	return dara.Validate(s)
}
