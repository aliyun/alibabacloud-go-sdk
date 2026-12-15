// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteProtectedOriginalUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CompleteProtectedOriginalUploadRequestBody) *CompleteProtectedOriginalUploadRequest
	GetBody() *CompleteProtectedOriginalUploadRequestBody
}

type CompleteProtectedOriginalUploadRequest struct {
	// 使用上传分片时相同的资产 ID、文件大小和校验值。
	//
	// This parameter is required.
	Body *CompleteProtectedOriginalUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s CompleteProtectedOriginalUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadRequest) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadRequest) GetBody() *CompleteProtectedOriginalUploadRequestBody {
	return s.Body
}

func (s *CompleteProtectedOriginalUploadRequest) SetBody(v *CompleteProtectedOriginalUploadRequestBody) *CompleteProtectedOriginalUploadRequest {
	s.Body = v
	return s
}

func (s *CompleteProtectedOriginalUploadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CompleteProtectedOriginalUploadRequestBody struct {
	// 原件名称及受支持的扩展名。
	//
	// This parameter is required.
	//
	// example:
	//
	// guide.txt
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// 完整文件原始字节的 SHA-256，64 位小写十六进制。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	FileSha256 *string `json:"fileSha256,omitempty" xml:"fileSha256,omitempty"`
	// 解码后的总字节数，范围为 1 至 52428800。
	//
	// This parameter is required.
	//
	// example:
	//
	// 4
	FileSize *int64 `json:"fileSize,omitempty" xml:"fileSize,omitempty"`
}

func (s CompleteProtectedOriginalUploadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CompleteProtectedOriginalUploadRequestBody) GoString() string {
	return s.String()
}

func (s *CompleteProtectedOriginalUploadRequestBody) GetFileName() *string {
	return s.FileName
}

func (s *CompleteProtectedOriginalUploadRequestBody) GetFileSha256() *string {
	return s.FileSha256
}

func (s *CompleteProtectedOriginalUploadRequestBody) GetFileSize() *int64 {
	return s.FileSize
}

func (s *CompleteProtectedOriginalUploadRequestBody) SetFileName(v string) *CompleteProtectedOriginalUploadRequestBody {
	s.FileName = &v
	return s
}

func (s *CompleteProtectedOriginalUploadRequestBody) SetFileSha256(v string) *CompleteProtectedOriginalUploadRequestBody {
	s.FileSha256 = &v
	return s
}

func (s *CompleteProtectedOriginalUploadRequestBody) SetFileSize(v int64) *CompleteProtectedOriginalUploadRequestBody {
	s.FileSize = &v
	return s
}

func (s *CompleteProtectedOriginalUploadRequestBody) Validate() error {
	return dara.Validate(s)
}
