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
	// The client token that is used to ensure idempotence. Keep the same value for retries of the same logical request, and use a new value for a new request. The value can be up to 128 characters in length.
	//
	// example:
	//
	// 559042c9-b928-4aec-ba5f-44bbf6e81ba6
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The file name extension, such as `.png` or `.mp4`.
	//
	// This parameter is required.
	//
	// example:
	//
	// .png
	FileExt *string `json:"FileExt,omitempty" xml:"FileExt,omitempty"`
	// The name of the file to be uploaded. The value can be up to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// travel-cup.png
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The business purpose tag of the file. The value must be 1 to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// ImageInput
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
