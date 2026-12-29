// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertId(v int64) *DeleteUserCertificateRequest
	GetCertId() *int64
	SetClientToken(v string) *DeleteUserCertificateRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteUserCertificateRequest
	GetDryRun() *bool
}

type DeleteUserCertificateRequest struct {
	// The certificate ID.
	//
	// > You can call the [ListUserCertificateOrder](https://help.aliyun.com/document_detail/455804.html) operation to obtain the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7562353
	CertId *int64 `json:"CertId,omitempty" xml:"CertId,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The value can contain a maximum of 64 ASCII characters and cannot contain non-ASCII characters.
	//
	// example:
	//
	// delete-cert-20261110-a5d8e3f1
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the deletion request, including checks on permissions and instance status. Valid values:
	//
	// - **false*	- (default): Sends a normal request. If the request passes the check, the transit router instance is directly deleted.
	//
	// - **true**: Sends a dry run request. Only the check is performed, and the transit router instance is not deleted. Check items include whether required parameters are specified and the request format. If the check fails, the corresponding error is returned. If the check succeeds, the `DryRunOperation` error code is returned.
	//
	// example:
	//
	// False
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s DeleteUserCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserCertificateRequest) GoString() string {
	return s.String()
}

func (s *DeleteUserCertificateRequest) GetCertId() *int64 {
	return s.CertId
}

func (s *DeleteUserCertificateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteUserCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteUserCertificateRequest) SetCertId(v int64) *DeleteUserCertificateRequest {
	s.CertId = &v
	return s
}

func (s *DeleteUserCertificateRequest) SetClientToken(v string) *DeleteUserCertificateRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteUserCertificateRequest) SetDryRun(v bool) *DeleteUserCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteUserCertificateRequest) Validate() error {
	return dara.Validate(s)
}
