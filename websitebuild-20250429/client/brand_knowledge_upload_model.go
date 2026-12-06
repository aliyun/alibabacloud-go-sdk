// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeUpload interface {
	dara.Model
	String() string
	GoString() string
	SetDocumentId(v string) *BrandKnowledgeUpload
	GetDocumentId() *string
	SetExpiresAt(v int64) *BrandKnowledgeUpload
	GetExpiresAt() *int64
	SetFormFields(v map[string]*string) *BrandKnowledgeUpload
	GetFormFields() map[string]*string
	SetHeaders(v map[string]*string) *BrandKnowledgeUpload
	GetHeaders() map[string]*string
	SetMethod(v string) *BrandKnowledgeUpload
	GetMethod() *string
	SetUploadUrl(v string) *BrandKnowledgeUpload
	GetUploadUrl() *string
}

type BrandKnowledgeUpload struct {
	// The knowledge base document ID.
	//
	// example:
	//
	// bkd_example001
	DocumentId *string `json:"DocumentId,omitempty" xml:"DocumentId,omitempty"`
	// The expiration time of the temporary URL, in UNIX milliseconds.
	//
	// example:
	//
	// 1795659000000
	ExpiresAt *int64 `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// The fields to be submitted as-is during form upload.
	//
	// example:
	//
	// {"key":"example/document.pdf"}
	FormFields map[string]*string `json:"FormFields,omitempty" xml:"FormFields,omitempty"`
	// The HTTP request headers included in the upload request.
	//
	// example:
	//
	// {"Content-Type":"application/pdf"}
	Headers map[string]*string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	// The HTTP method used for uploading original documents.
	//
	// example:
	//
	// POST
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// The temporary destination URL for uploading original documents.
	//
	// example:
	//
	// https://example.com/upload
	UploadUrl *string `json:"UploadUrl,omitempty" xml:"UploadUrl,omitempty"`
}

func (s BrandKnowledgeUpload) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeUpload) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeUpload) GetDocumentId() *string {
	return s.DocumentId
}

func (s *BrandKnowledgeUpload) GetExpiresAt() *int64 {
	return s.ExpiresAt
}

func (s *BrandKnowledgeUpload) GetFormFields() map[string]*string {
	return s.FormFields
}

func (s *BrandKnowledgeUpload) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BrandKnowledgeUpload) GetMethod() *string {
	return s.Method
}

func (s *BrandKnowledgeUpload) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *BrandKnowledgeUpload) SetDocumentId(v string) *BrandKnowledgeUpload {
	s.DocumentId = &v
	return s
}

func (s *BrandKnowledgeUpload) SetExpiresAt(v int64) *BrandKnowledgeUpload {
	s.ExpiresAt = &v
	return s
}

func (s *BrandKnowledgeUpload) SetFormFields(v map[string]*string) *BrandKnowledgeUpload {
	s.FormFields = v
	return s
}

func (s *BrandKnowledgeUpload) SetHeaders(v map[string]*string) *BrandKnowledgeUpload {
	s.Headers = v
	return s
}

func (s *BrandKnowledgeUpload) SetMethod(v string) *BrandKnowledgeUpload {
	s.Method = &v
	return s
}

func (s *BrandKnowledgeUpload) SetUploadUrl(v string) *BrandKnowledgeUpload {
	s.UploadUrl = &v
	return s
}

func (s *BrandKnowledgeUpload) Validate() error {
	return dara.Validate(s)
}
