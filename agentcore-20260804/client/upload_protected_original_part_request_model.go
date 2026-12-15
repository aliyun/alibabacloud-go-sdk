// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalPartRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UploadProtectedOriginalPartRequestBody) *UploadProtectedOriginalPartRequest
	GetBody() *UploadProtectedOriginalPartRequestBody
}

type UploadProtectedOriginalPartRequest struct {
	// 每片 4 MiB，末片可小于 4 MiB。同一资产 ID 和文件校验值可以乱序上传和重试。
	//
	// This parameter is required.
	Body *UploadProtectedOriginalPartRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UploadProtectedOriginalPartRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartRequest) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartRequest) GetBody() *UploadProtectedOriginalPartRequestBody {
	return s.Body
}

func (s *UploadProtectedOriginalPartRequest) SetBody(v *UploadProtectedOriginalPartRequestBody) *UploadProtectedOriginalPartRequest {
	s.Body = v
	return s
}

func (s *UploadProtectedOriginalPartRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalPartRequestBody struct {
	// 当前分片原始字节的标准 Base64 编码。
	//
	// This parameter is required.
	//
	// example:
	//
	// dGVzdA==
	ContentBase64 *string `json:"contentBase64,omitempty" xml:"contentBase64,omitempty"`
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
	// 从 1 开始，最多 13 片。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PartNumber *int32 `json:"partNumber,omitempty" xml:"partNumber,omitempty"`
	// 本片原始字节的 SHA-256，64 位小写十六进制。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	PartSha256 *string `json:"partSha256,omitempty" xml:"partSha256,omitempty"`
}

func (s UploadProtectedOriginalPartRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalPartRequestBody) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalPartRequestBody) GetContentBase64() *string {
	return s.ContentBase64
}

func (s *UploadProtectedOriginalPartRequestBody) GetFileSha256() *string {
	return s.FileSha256
}

func (s *UploadProtectedOriginalPartRequestBody) GetFileSize() *int64 {
	return s.FileSize
}

func (s *UploadProtectedOriginalPartRequestBody) GetPartNumber() *int32 {
	return s.PartNumber
}

func (s *UploadProtectedOriginalPartRequestBody) GetPartSha256() *string {
	return s.PartSha256
}

func (s *UploadProtectedOriginalPartRequestBody) SetContentBase64(v string) *UploadProtectedOriginalPartRequestBody {
	s.ContentBase64 = &v
	return s
}

func (s *UploadProtectedOriginalPartRequestBody) SetFileSha256(v string) *UploadProtectedOriginalPartRequestBody {
	s.FileSha256 = &v
	return s
}

func (s *UploadProtectedOriginalPartRequestBody) SetFileSize(v int64) *UploadProtectedOriginalPartRequestBody {
	s.FileSize = &v
	return s
}

func (s *UploadProtectedOriginalPartRequestBody) SetPartNumber(v int32) *UploadProtectedOriginalPartRequestBody {
	s.PartNumber = &v
	return s
}

func (s *UploadProtectedOriginalPartRequestBody) SetPartSha256(v string) *UploadProtectedOriginalPartRequestBody {
	s.PartSha256 = &v
	return s
}

func (s *UploadProtectedOriginalPartRequestBody) Validate() error {
	return dara.Validate(s)
}
