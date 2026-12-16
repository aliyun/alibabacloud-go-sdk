// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssociateVpnGatewayWithCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateId(v string) *AssociateVpnGatewayWithCertificateRequest
	GetCertificateId() *string
	SetCertificateType(v string) *AssociateVpnGatewayWithCertificateRequest
	GetCertificateType() *string
	SetClientToken(v string) *AssociateVpnGatewayWithCertificateRequest
	GetClientToken() *string
	SetDryRun(v bool) *AssociateVpnGatewayWithCertificateRequest
	GetDryRun() *bool
	SetRegionId(v string) *AssociateVpnGatewayWithCertificateRequest
	GetRegionId() *string
	SetVpnGatewayId(v string) *AssociateVpnGatewayWithCertificateRequest
	GetVpnGatewayId() *string
}

type AssociateVpnGatewayWithCertificateRequest struct {
	// The certificate ID.
	//
	// - Only SM VPN gateways support associating SSL certificates.
	//
	// - The SSL certificate must use the SM algorithm.
	//
	// - An SM VPN gateway must be associated with two SSL certificates, one as the encryption certificate and the other as the signing certificate. The same SSL certificate cannot be used as both the encryption certificate and the signing certificate for the same VPN gateway instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6bfe4218-ea1d****
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The type of the certificate. Valid values:
	//
	// - **Encryption**: The SSL certificate is used as an encrypt certificate.
	//
	// - **Signature**: The SSL certificate is used as a signing certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// Signature
	CertificateType *string `json:"CertificateType,omitempty" xml:"CertificateType,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 0c593ea1-3bea****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: Prechecks the request without performing the association operation. The system checks whether required parameters are specified, the request format, and the instance status. If the request fails the precheck, an error is returned. If the request passes the precheck, the request ID is returned.
	//
	// - **false*	- (default): Sends the request. If the request passes the precheck, the VPN gateway is associated with the certificate.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The region ID of the VPN gateway.
	//
	// You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The VPN gateway instance ID.
	//
	// > Only SM VPN gateways support attaching certificates.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpn-bp1q8bgx4xnkm2ogj****
	VpnGatewayId *string `json:"VpnGatewayId,omitempty" xml:"VpnGatewayId,omitempty"`
}

func (s AssociateVpnGatewayWithCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s AssociateVpnGatewayWithCertificateRequest) GoString() string {
	return s.String()
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetCertificateId() *string {
	return s.CertificateId
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetCertificateType() *string {
	return s.CertificateType
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AssociateVpnGatewayWithCertificateRequest) GetVpnGatewayId() *string {
	return s.VpnGatewayId
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetCertificateId(v string) *AssociateVpnGatewayWithCertificateRequest {
	s.CertificateId = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetCertificateType(v string) *AssociateVpnGatewayWithCertificateRequest {
	s.CertificateType = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetClientToken(v string) *AssociateVpnGatewayWithCertificateRequest {
	s.ClientToken = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetDryRun(v bool) *AssociateVpnGatewayWithCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetRegionId(v string) *AssociateVpnGatewayWithCertificateRequest {
	s.RegionId = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) SetVpnGatewayId(v string) *AssociateVpnGatewayWithCertificateRequest {
	s.VpnGatewayId = &v
	return s
}

func (s *AssociateVpnGatewayWithCertificateRequest) Validate() error {
	return dara.Validate(s)
}
