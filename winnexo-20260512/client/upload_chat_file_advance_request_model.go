// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iUploadChatFileAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *UploadChatFileAdvanceRequest
	GetAppToken() *string
	SetContentType(v string) *UploadChatFileAdvanceRequest
	GetContentType() *string
	SetFileName(v string) *UploadChatFileAdvanceRequest
	GetFileName() *string
	SetFileUrlObject(v io.Reader) *UploadChatFileAdvanceRequest
	GetFileUrlObject() io.Reader
	SetOperatingObjectName(v string) *UploadChatFileAdvanceRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *UploadChatFileAdvanceRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UploadChatFileAdvanceRequest
	GetOpsUserId() *string
	SetTenantId(v string) *UploadChatFileAdvanceRequest
	GetTenantId() *string
}

type UploadChatFileAdvanceRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The content type of the file. Valid values:
	//
	// - **image**: Image.
	//
	// - **document**: General document.
	//
	// - **alidoc**: AliDoc.
	//
	// - **text**: Text.
	//
	// - **video**: Video.
	//
	// - **audio**: Audio.
	//
	// - **archive**: Archive.
	//
	// - **app**: Application.
	//
	// - **link**: Shortcut.
	//
	// - **other**: Other.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The full path name of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// report.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The Yida attachment URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// http://winnexo-file-transfer.oss-cn-hangzhou.aliyuncs.com/openapi/2026-08-06/9f8c2a1b
	FileUrlObject io.Reader `json:"fileUrl,omitempty" xml:"fileUrl,omitempty"`
	// The name of the digital employee (the operating object name, optional).
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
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

func (s UploadChatFileAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadChatFileAdvanceRequest) GoString() string {
	return s.String()
}

func (s *UploadChatFileAdvanceRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UploadChatFileAdvanceRequest) GetContentType() *string {
	return s.ContentType
}

func (s *UploadChatFileAdvanceRequest) GetFileName() *string {
	return s.FileName
}

func (s *UploadChatFileAdvanceRequest) GetFileUrlObject() io.Reader {
	return s.FileUrlObject
}

func (s *UploadChatFileAdvanceRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *UploadChatFileAdvanceRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UploadChatFileAdvanceRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UploadChatFileAdvanceRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UploadChatFileAdvanceRequest) SetAppToken(v string) *UploadChatFileAdvanceRequest {
	s.AppToken = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetContentType(v string) *UploadChatFileAdvanceRequest {
	s.ContentType = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetFileName(v string) *UploadChatFileAdvanceRequest {
	s.FileName = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetFileUrlObject(v io.Reader) *UploadChatFileAdvanceRequest {
	s.FileUrlObject = v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetOperatingObjectName(v string) *UploadChatFileAdvanceRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetOpsUserCode(v string) *UploadChatFileAdvanceRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetOpsUserId(v string) *UploadChatFileAdvanceRequest {
	s.OpsUserId = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) SetTenantId(v string) *UploadChatFileAdvanceRequest {
	s.TenantId = &v
	return s
}

func (s *UploadChatFileAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
