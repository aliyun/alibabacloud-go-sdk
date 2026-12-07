// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAttachmentsUploadTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileExtension(v string) *CreateAttachmentsUploadTaskRequest
	GetFileExtension() *string
	SetSourceName(v string) *CreateAttachmentsUploadTaskRequest
	GetSourceName() *string
}

type CreateAttachmentsUploadTaskRequest struct {
	// The lowercase file name extension without a leading dot. Supported image formats include jpg, jpeg, png, bmp, and webp. Supported document and compressed archive formats include md, markdown, pdf, doc, docx, dot, dotx, docm, dotm, rtf, odt, xls, xlsx, xlsm, csv, tsv, ppt, pptx, potx, pptm, potm, ppsm, zip, tar, gz, tgz, bz2, and xz. The actual supported formats are subject to the server-side limits. If the format is not allowed, HTTP 400 (InvalidParameter.FileExtensionNotAllowed) is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// md
	FileExtension *string `json:"fileExtension,omitempty" xml:"fileExtension,omitempty"`
	// The original file name. We recommend that you include the file extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// report.md
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
}

func (s CreateAttachmentsUploadTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAttachmentsUploadTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateAttachmentsUploadTaskRequest) GetFileExtension() *string {
	return s.FileExtension
}

func (s *CreateAttachmentsUploadTaskRequest) GetSourceName() *string {
	return s.SourceName
}

func (s *CreateAttachmentsUploadTaskRequest) SetFileExtension(v string) *CreateAttachmentsUploadTaskRequest {
	s.FileExtension = &v
	return s
}

func (s *CreateAttachmentsUploadTaskRequest) SetSourceName(v string) *CreateAttachmentsUploadTaskRequest {
	s.SourceName = &v
	return s
}

func (s *CreateAttachmentsUploadTaskRequest) Validate() error {
	return dara.Validate(s)
}
