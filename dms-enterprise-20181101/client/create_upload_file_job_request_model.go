// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadFileJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *CreateUploadFileJobRequest
	GetFileName() *string
	SetFileSource(v string) *CreateUploadFileJobRequest
	GetFileSource() *string
	SetTid(v int64) *CreateUploadFileJobRequest
	GetTid() *int64
	SetUploadURL(v string) *CreateUploadFileJobRequest
	GetUploadURL() *string
}

type CreateUploadFileJobRequest struct {
	// The file name.
	//
	// > The file name must end with .txt or .sql, such as test.txt or test.sql.
	//
	// This parameter is required.
	//
	// example:
	//
	// test.txt
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The purpose of the uploaded attachment. Valid values:
	//
	// - **datacorrect**: Data change ticket.
	//
	// - **order_info_attachment**: Ticket attachment.
	//
	// - **big-file**: Batch data import.
	//
	// - **sqlreview**: SQL review.
	//
	// This parameter is required.
	//
	// example:
	//
	// datacorrect
	FileSource *string `json:"FileSource,omitempty" xml:"FileSource,omitempty"`
	// The tenant ID.
	//
	// > You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) operation to obtain this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
	// The URL of the uploaded attachment. Only HTTP and HTTPS URLs are supported.
	//
	// > You can upload an object to a bucket and obtain the shared URL of the object. For more information, see [Share objects](https://help.aliyun.com/document_detail/195674.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// https://XXX.oss-cn-hangzhou.aliyuncs.com/test.txt
	UploadURL *string `json:"UploadURL,omitempty" xml:"UploadURL,omitempty"`
}

func (s CreateUploadFileJobRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadFileJobRequest) GoString() string {
	return s.String()
}

func (s *CreateUploadFileJobRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateUploadFileJobRequest) GetFileSource() *string {
	return s.FileSource
}

func (s *CreateUploadFileJobRequest) GetTid() *int64 {
	return s.Tid
}

func (s *CreateUploadFileJobRequest) GetUploadURL() *string {
	return s.UploadURL
}

func (s *CreateUploadFileJobRequest) SetFileName(v string) *CreateUploadFileJobRequest {
	s.FileName = &v
	return s
}

func (s *CreateUploadFileJobRequest) SetFileSource(v string) *CreateUploadFileJobRequest {
	s.FileSource = &v
	return s
}

func (s *CreateUploadFileJobRequest) SetTid(v int64) *CreateUploadFileJobRequest {
	s.Tid = &v
	return s
}

func (s *CreateUploadFileJobRequest) SetUploadURL(v string) *CreateUploadFileJobRequest {
	s.UploadURL = &v
	return s
}

func (s *CreateUploadFileJobRequest) Validate() error {
	return dara.Validate(s)
}
