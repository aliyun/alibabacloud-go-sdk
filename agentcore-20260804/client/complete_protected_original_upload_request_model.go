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
	// The original document information. You must use the same asset ID, file size, and checksum as those used when uploading the chunks.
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
	// The name and supported extension of the original document.
	//
	// This parameter is required.
	//
	// example:
	//
	// guide.txt
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The SHA-256 hash of the raw bytes of the complete file, represented as a 64-character lowercase hexadecimal string.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
	FileSha256 *string `json:"fileSha256,omitempty" xml:"fileSha256,omitempty"`
	// The total number of bytes after decoding. Valid values: 1 to 52428800.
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
