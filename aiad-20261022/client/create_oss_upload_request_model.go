// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOssUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateOssUploadRequest
	GetClientToken() *string
	SetFileExt(v string) *CreateOssUploadRequest
	GetFileExt() *string
	SetFileName(v string) *CreateOssUploadRequest
	GetFileName() *string
	SetFileType(v string) *CreateOssUploadRequest
	GetFileType() *string
}

type CreateOssUploadRequest struct {
	// 幂等提交键；同一次逻辑请求重试保持不变，新请求换新值。具体必填性见本行。
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 扩展名，按配置白名单校验，可使用 .png / .mp4 等。
	//
	// This parameter is required.
	FileExt *string `json:"FileExt,omitempty" xml:"FileExt,omitempty"`
	// 文件名；媒资查询结果中为可下载名称。
	//
	// This parameter is required.
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// 业务用途标记，非空且最长 64 字符；不是 MIME Type 枚举。
	//
	// This parameter is required.
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
}

func (s CreateOssUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOssUploadRequest) GoString() string {
	return s.String()
}

func (s *CreateOssUploadRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateOssUploadRequest) GetFileExt() *string {
	return s.FileExt
}

func (s *CreateOssUploadRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateOssUploadRequest) GetFileType() *string {
	return s.FileType
}

func (s *CreateOssUploadRequest) SetClientToken(v string) *CreateOssUploadRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateOssUploadRequest) SetFileExt(v string) *CreateOssUploadRequest {
	s.FileExt = &v
	return s
}

func (s *CreateOssUploadRequest) SetFileName(v string) *CreateOssUploadRequest {
	s.FileName = &v
	return s
}

func (s *CreateOssUploadRequest) SetFileType(v string) *CreateOssUploadRequest {
	s.FileType = &v
	return s
}

func (s *CreateOssUploadRequest) Validate() error {
	return dara.Validate(s)
}
