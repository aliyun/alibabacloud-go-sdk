// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImportCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateFile(v string) *ImportCertificateRequest
	GetCertificateFile() *string
	SetDescription(v string) *ImportCertificateRequest
	GetDescription() *string
	SetName(v string) *ImportCertificateRequest
	GetName() *string
	SetProjectId(v int64) *ImportCertificateRequest
	GetProjectId() *int64
}

type ImportCertificateRequest struct {
	// The OSS object URL in the HTTP request. When you use the SDK for Java to import a local certificate, pass the file stream to `ImportCertificateAdvanceRequest.setCertificateFileObject` and then call `importCertificateAdvance`. The SDK applies for an upload location, uploads the certificate to the OSS location specified by the platform, and automatically populates `CertificateFile`. You do not need to prepare a bucket or a public URL. The following example value shows only the format of the object URL after the upload.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example-upload-bucket.oss-cn-shanghai.aliyuncs.com/certificate_01
	CertificateFile *string `json:"CertificateFile,omitempty" xml:"CertificateFile,omitempty"`
	// The description.
	//
	// example:
	//
	// This is a file
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the certificate file. The name must be unique within a project.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca1.crt
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the project to which the certificate file belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 106560
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ImportCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s ImportCertificateRequest) GoString() string {
	return s.String()
}

func (s *ImportCertificateRequest) GetCertificateFile() *string {
	return s.CertificateFile
}

func (s *ImportCertificateRequest) GetDescription() *string {
	return s.Description
}

func (s *ImportCertificateRequest) GetName() *string {
	return s.Name
}

func (s *ImportCertificateRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ImportCertificateRequest) SetCertificateFile(v string) *ImportCertificateRequest {
	s.CertificateFile = &v
	return s
}

func (s *ImportCertificateRequest) SetDescription(v string) *ImportCertificateRequest {
	s.Description = &v
	return s
}

func (s *ImportCertificateRequest) SetName(v string) *ImportCertificateRequest {
	s.Name = &v
	return s
}

func (s *ImportCertificateRequest) SetProjectId(v int64) *ImportCertificateRequest {
	s.ProjectId = &v
	return s
}

func (s *ImportCertificateRequest) Validate() error {
	return dara.Validate(s)
}
