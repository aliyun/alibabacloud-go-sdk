// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelPendingCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *CancelPendingCertificateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *CancelPendingCertificateRequest
	GetInstanceId() *string
}

type CancelPendingCertificateRequest struct {
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - **true**: performs a dry run without creating an application load balancing instance. The system checks whether required parameters are specified, and validates the request format and business limits. If the request fails the dry run, the corresponding error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, an HTTP 2xx status code is returned and the operation is directly performed.
	//
	// example:
	//
	// False
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cas_dv-cn-rp643r82d0i1
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s CancelPendingCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelPendingCertificateRequest) GoString() string {
	return s.String()
}

func (s *CancelPendingCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CancelPendingCertificateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CancelPendingCertificateRequest) SetDryRun(v bool) *CancelPendingCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *CancelPendingCertificateRequest) SetInstanceId(v string) *CancelPendingCertificateRequest {
	s.InstanceId = &v
	return s
}

func (s *CancelPendingCertificateRequest) Validate() error {
	return dara.Validate(s)
}
