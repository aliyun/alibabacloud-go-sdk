// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevokeCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateId(v int64) *RevokeCertificateRequest
	GetCertificateId() *int64
	SetDryRun(v bool) *RevokeCertificateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *RevokeCertificateRequest
	GetInstanceId() *string
}

type RevokeCertificateRequest struct {
	// The ID of the certificate to be revoked.
	//
	// example:
	//
	// 51001
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - **true**: Performs a dry run without reserving resources. The system checks whether all required parameters are specified, validates the request format, and checks business limits. If the check fails, the corresponding error is returned. If the check passes, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): Sends a regular request. If the check passes, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID. This parameter only accepts V2.0 subscription certificate instances (certificates purchased from CAs such as DigiCert or GeoTrust, with the InstanceId format cas-cn-*). Uploaded certificates (cas-upload-*) are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// cas-cn-68n1mm16****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s RevokeCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s RevokeCertificateRequest) GoString() string {
	return s.String()
}

func (s *RevokeCertificateRequest) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *RevokeCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RevokeCertificateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RevokeCertificateRequest) SetCertificateId(v int64) *RevokeCertificateRequest {
	s.CertificateId = &v
	return s
}

func (s *RevokeCertificateRequest) SetDryRun(v bool) *RevokeCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *RevokeCertificateRequest) SetInstanceId(v string) *RevokeCertificateRequest {
	s.InstanceId = &v
	return s
}

func (s *RevokeCertificateRequest) Validate() error {
	return dara.Validate(s)
}
