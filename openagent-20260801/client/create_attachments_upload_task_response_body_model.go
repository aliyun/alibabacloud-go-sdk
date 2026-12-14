// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAttachmentsUploadTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateAttachmentsUploadTaskResponseBodyData) *CreateAttachmentsUploadTaskResponseBody
	GetData() *CreateAttachmentsUploadTaskResponseBodyData
	SetRequestId(v string) *CreateAttachmentsUploadTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAttachmentsUploadTaskResponseBody
	GetSuccess() *bool
}

type CreateAttachmentsUploadTaskResponseBody struct {
	// The session attachment upload task and direct upload credential information.
	//
	// This parameter is required.
	Data *CreateAttachmentsUploadTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateAttachmentsUploadTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAttachmentsUploadTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAttachmentsUploadTaskResponseBody) GetData() *CreateAttachmentsUploadTaskResponseBodyData {
	return s.Data
}

func (s *CreateAttachmentsUploadTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAttachmentsUploadTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAttachmentsUploadTaskResponseBody) SetData(v *CreateAttachmentsUploadTaskResponseBodyData) *CreateAttachmentsUploadTaskResponseBody {
	s.Data = v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBody) SetRequestId(v string) *CreateAttachmentsUploadTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBody) SetSuccess(v bool) *CreateAttachmentsUploadTaskResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAttachmentsUploadTaskResponseBodyData struct {
	// The expiration time of the credential or download URL, in ISO 8601 format (UTC).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-01-01T00:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The ID of the attachment file, returned by the upload task creation API.
	//
	// This parameter is required.
	//
	// example:
	//
	// att_12345678
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	// The set of signature fields required for direct form-based upload. When uploading the file, you must submit all key-value pairs as form fields exactly as they are.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"key":"source/att_12345678.md","policy":"eyJleHBpcmF0aW9uIjoiMjAyNi0wMS0wMVQwMDoxNTowMFoifQ==","x-oss-signature-version":"OSS4-HMAC-SHA256"}
	FormFields map[string]*string `json:"formFields,omitempty" xml:"formFields,omitempty"`
	// The destination HTTPS URL for direct form-based upload of the file (HTTP POST multipart/form-data).
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com
	UploadUrl *string `json:"uploadUrl,omitempty" xml:"uploadUrl,omitempty"`
	// The relative path of the file in the session workspace. This path is consistent with the workspacePath returned when the upload task is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// source/att_12345678.md
	WorkspacePath *string `json:"workspacePath,omitempty" xml:"workspacePath,omitempty"`
}

func (s CreateAttachmentsUploadTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAttachmentsUploadTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) GetFormFields() map[string]*string {
	return s.FormFields
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) GetWorkspacePath() *string {
	return s.WorkspacePath
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) SetExpiresAt(v string) *CreateAttachmentsUploadTaskResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) SetFileId(v string) *CreateAttachmentsUploadTaskResponseBodyData {
	s.FileId = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) SetFormFields(v map[string]*string) *CreateAttachmentsUploadTaskResponseBodyData {
	s.FormFields = v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) SetUploadUrl(v string) *CreateAttachmentsUploadTaskResponseBodyData {
	s.UploadUrl = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) SetWorkspacePath(v string) *CreateAttachmentsUploadTaskResponseBodyData {
	s.WorkspacePath = &v
	return s
}

func (s *CreateAttachmentsUploadTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
