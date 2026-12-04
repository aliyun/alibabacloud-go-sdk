// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceGroupSourceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *ReplaceGroupSourceFileRequest
	GetAppToken() *string
	SetFileName(v string) *ReplaceGroupSourceFileRequest
	GetFileName() *string
	SetFilePath(v string) *ReplaceGroupSourceFileRequest
	GetFilePath() *string
	SetFilePublicUrl(v string) *ReplaceGroupSourceFileRequest
	GetFilePublicUrl() *string
	SetFileRecordId(v string) *ReplaceGroupSourceFileRequest
	GetFileRecordId() *string
	SetForceSync(v bool) *ReplaceGroupSourceFileRequest
	GetForceSync() *bool
	SetGroupId(v string) *ReplaceGroupSourceFileRequest
	GetGroupId() *string
	SetOpsUserCode(v string) *ReplaceGroupSourceFileRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *ReplaceGroupSourceFileRequest
	GetOpsUserId() *string
	SetSourceId(v string) *ReplaceGroupSourceFileRequest
	GetSourceId() *string
	SetTenantId(v string) *ReplaceGroupSourceFileRequest
	GetTenantId() *string
}

type ReplaceGroupSourceFileRequest struct {
	// The platform application token issued by the console. If specified, the operation is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The new file name. This parameter is optional. If this parameter is not specified or is left empty, the original file name is retained.
	//
	// example:
	//
	// example
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The OSS persistence address of the replaced file.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://example/new.txt
	FilePath *string `json:"filePath,omitempty" xml:"filePath,omitempty"`
	// The OSS persistence address of the replaced file.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/new.txt
	FilePublicUrl *string `json:"filePublicUrl,omitempty" xml:"filePublicUrl,omitempty"`
	// The record ID of the replaced file.
	//
	// This parameter is required.
	//
	// example:
	//
	// file_example
	FileRecordId *string `json:"fileRecordId,omitempty" xml:"fileRecordId,omitempty"`
	// Specifies whether to synchronously wait for the re-parsing to complete. Default value: false. If set to false, the task is enqueued asynchronously.
	//
	// example:
	//
	// false
	ForceSync *bool `json:"forceSync,omitempty" xml:"forceSync,omitempty"`
	// The project group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// group_example
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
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
	// The data source ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// source_example
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The tenant ID. This is a common parameter. For winnexo-cli, explicitly pass this parameter by using `--tenant-id`.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ReplaceGroupSourceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplaceGroupSourceFileRequest) GoString() string {
	return s.String()
}

func (s *ReplaceGroupSourceFileRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *ReplaceGroupSourceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *ReplaceGroupSourceFileRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *ReplaceGroupSourceFileRequest) GetFilePublicUrl() *string {
	return s.FilePublicUrl
}

func (s *ReplaceGroupSourceFileRequest) GetFileRecordId() *string {
	return s.FileRecordId
}

func (s *ReplaceGroupSourceFileRequest) GetForceSync() *bool {
	return s.ForceSync
}

func (s *ReplaceGroupSourceFileRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *ReplaceGroupSourceFileRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *ReplaceGroupSourceFileRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *ReplaceGroupSourceFileRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ReplaceGroupSourceFileRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ReplaceGroupSourceFileRequest) SetAppToken(v string) *ReplaceGroupSourceFileRequest {
	s.AppToken = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetFileName(v string) *ReplaceGroupSourceFileRequest {
	s.FileName = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetFilePath(v string) *ReplaceGroupSourceFileRequest {
	s.FilePath = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetFilePublicUrl(v string) *ReplaceGroupSourceFileRequest {
	s.FilePublicUrl = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetFileRecordId(v string) *ReplaceGroupSourceFileRequest {
	s.FileRecordId = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetForceSync(v bool) *ReplaceGroupSourceFileRequest {
	s.ForceSync = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetGroupId(v string) *ReplaceGroupSourceFileRequest {
	s.GroupId = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetOpsUserCode(v string) *ReplaceGroupSourceFileRequest {
	s.OpsUserCode = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetOpsUserId(v string) *ReplaceGroupSourceFileRequest {
	s.OpsUserId = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetSourceId(v string) *ReplaceGroupSourceFileRequest {
	s.SourceId = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) SetTenantId(v string) *ReplaceGroupSourceFileRequest {
	s.TenantId = &v
	return s
}

func (s *ReplaceGroupSourceFileRequest) Validate() error {
	return dara.Validate(s)
}
