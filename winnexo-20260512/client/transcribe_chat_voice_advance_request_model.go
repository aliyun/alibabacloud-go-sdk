// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iTranscribeChatVoiceAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *TranscribeChatVoiceAdvanceRequest
	GetAppToken() *string
	SetContentType(v string) *TranscribeChatVoiceAdvanceRequest
	GetContentType() *string
	SetFileContentBase64(v string) *TranscribeChatVoiceAdvanceRequest
	GetFileContentBase64() *string
	SetFileName(v string) *TranscribeChatVoiceAdvanceRequest
	GetFileName() *string
	SetFileUrlObject(v io.Reader) *TranscribeChatVoiceAdvanceRequest
	GetFileUrlObject() io.Reader
	SetOpsUserCode(v string) *TranscribeChatVoiceAdvanceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *TranscribeChatVoiceAdvanceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *TranscribeChatVoiceAdvanceRequest
	GetTenantId() *string
}

type TranscribeChatVoiceAdvanceRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The content type of the file. Valid values:
	//
	// - **image**: image
	//
	// - **document**: general document
	//
	// - **alidoc**: AliDocs
	//
	// - **text**: text
	//
	// - **video**: video
	//
	// - **audio**: audio
	//
	// - **archive**: archive
	//
	// - **app**: application
	//
	// - **link**: shortcut
	//
	// - **other**: other
	//
	// example:
	//
	// audio/mpeg
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The standard Base64-encoded audio content, excluding the data URI prefix. This parameter and FileUrl are mutually exclusive.
	//
	// example:
	//
	// UklGRg==
	FileContentBase64 *string `json:"fileContentBase64,omitempty" xml:"fileContentBase64,omitempty"`
	// The full path and name of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// meeting.mp3
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The publicly accessible URL of the attachment.
	//
	// example:
	//
	// http://winnexo-file-transfer.oss-cn-hangzhou.aliyuncs.com/openapi/2026-09-08/9f8c2a1b
	FileUrlObject io.Reader `json:"fileUrl,omitempty" xml:"fileUrl,omitempty"`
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
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s TranscribeChatVoiceAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s TranscribeChatVoiceAdvanceRequest) GoString() string {
	return s.String()
}

func (s *TranscribeChatVoiceAdvanceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *TranscribeChatVoiceAdvanceRequest) GetContentType() *string {
	return s.ContentType
}

func (s *TranscribeChatVoiceAdvanceRequest) GetFileContentBase64() *string {
	return s.FileContentBase64
}

func (s *TranscribeChatVoiceAdvanceRequest) GetFileName() *string {
	return s.FileName
}

func (s *TranscribeChatVoiceAdvanceRequest) GetFileUrlObject() io.Reader {
	return s.FileUrlObject
}

func (s *TranscribeChatVoiceAdvanceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *TranscribeChatVoiceAdvanceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *TranscribeChatVoiceAdvanceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *TranscribeChatVoiceAdvanceRequest) SetAppToken(v string) *TranscribeChatVoiceAdvanceRequest {
	s.AppToken = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetContentType(v string) *TranscribeChatVoiceAdvanceRequest {
	s.ContentType = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetFileContentBase64(v string) *TranscribeChatVoiceAdvanceRequest {
	s.FileContentBase64 = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetFileName(v string) *TranscribeChatVoiceAdvanceRequest {
	s.FileName = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetFileUrlObject(v io.Reader) *TranscribeChatVoiceAdvanceRequest {
	s.FileUrlObject = v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetOpsUserCode(v string) *TranscribeChatVoiceAdvanceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetOpsUserId(v string) *TranscribeChatVoiceAdvanceRequest {
	s.OpsUserId = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) SetTenantId(v string) *TranscribeChatVoiceAdvanceRequest {
	s.TenantId = &v
	return s
}

func (s *TranscribeChatVoiceAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
