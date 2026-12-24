// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDissociateAdditionalCertificatesFromListenerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificates(v []*DissociateAdditionalCertificatesFromListenerRequestCertificates) *DissociateAdditionalCertificatesFromListenerRequest
	GetCertificates() []*DissociateAdditionalCertificatesFromListenerRequestCertificates
	SetClientToken(v string) *DissociateAdditionalCertificatesFromListenerRequest
	GetClientToken() *string
	SetDryRun(v bool) *DissociateAdditionalCertificatesFromListenerRequest
	GetDryRun() *bool
	SetListenerId(v string) *DissociateAdditionalCertificatesFromListenerRequest
	GetListenerId() *string
}

type DissociateAdditionalCertificatesFromListenerRequest struct {
	// The list of additional certificates. Only server certificates are supported. You can specify up to 20 certificates.
	//
	// This parameter is required.
	Certificates []*DissociateAdditionalCertificatesFromListenerRequestCertificates `json:"Certificates,omitempty" xml:"Certificates,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the value from your client and make sure that the value is unique across different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: prechecks the request without dissociating the additional certificates from the HTTPS and QUIC listeners. The system checks whether required parameters are specified, the request format is valid, and the service limits are met. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends the request. If the request passes the precheck, the system returns an **HTTP 2xx*	- status code and performs the operation.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the listener. This parameter is valid only for HTTPS and QUIC listeners.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-5qnirjhpt7******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
}

func (s DissociateAdditionalCertificatesFromListenerRequest) String() string {
	return dara.Prettify(s)
}

func (s DissociateAdditionalCertificatesFromListenerRequest) GoString() string {
	return s.String()
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) GetCertificates() []*DissociateAdditionalCertificatesFromListenerRequestCertificates {
	return s.Certificates
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) SetCertificates(v []*DissociateAdditionalCertificatesFromListenerRequestCertificates) *DissociateAdditionalCertificatesFromListenerRequest {
	s.Certificates = v
	return s
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) SetClientToken(v string) *DissociateAdditionalCertificatesFromListenerRequest {
	s.ClientToken = &v
	return s
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) SetDryRun(v bool) *DissociateAdditionalCertificatesFromListenerRequest {
	s.DryRun = &v
	return s
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) SetListenerId(v string) *DissociateAdditionalCertificatesFromListenerRequest {
	s.ListenerId = &v
	return s
}

func (s *DissociateAdditionalCertificatesFromListenerRequest) Validate() error {
	if s.Certificates != nil {
		for _, item := range s.Certificates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DissociateAdditionalCertificatesFromListenerRequestCertificates struct {
	// The ID of the certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// 103****705-cn-hangzhou
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
}

func (s DissociateAdditionalCertificatesFromListenerRequestCertificates) String() string {
	return dara.Prettify(s)
}

func (s DissociateAdditionalCertificatesFromListenerRequestCertificates) GoString() string {
	return s.String()
}

func (s *DissociateAdditionalCertificatesFromListenerRequestCertificates) GetCertificateId() *string {
	return s.CertificateId
}

func (s *DissociateAdditionalCertificatesFromListenerRequestCertificates) SetCertificateId(v string) *DissociateAdditionalCertificatesFromListenerRequestCertificates {
	s.CertificateId = &v
	return s
}

func (s *DissociateAdditionalCertificatesFromListenerRequestCertificates) Validate() error {
	return dara.Validate(s)
}
