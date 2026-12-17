// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetVodDomainSSLCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertId(v int64) *SetVodDomainSSLCertificateRequest
	GetCertId() *int64
	SetCertName(v string) *SetVodDomainSSLCertificateRequest
	GetCertName() *string
	SetCertRegion(v string) *SetVodDomainSSLCertificateRequest
	GetCertRegion() *string
	SetCertType(v string) *SetVodDomainSSLCertificateRequest
	GetCertType() *string
	SetDomainName(v string) *SetVodDomainSSLCertificateRequest
	GetDomainName() *string
	SetEnv(v string) *SetVodDomainSSLCertificateRequest
	GetEnv() *string
	SetOwnerId(v int64) *SetVodDomainSSLCertificateRequest
	GetOwnerId() *int64
	SetSSLPri(v string) *SetVodDomainSSLCertificateRequest
	GetSSLPri() *string
	SetSSLProtocol(v string) *SetVodDomainSSLCertificateRequest
	GetSSLProtocol() *string
	SetSSLPub(v string) *SetVodDomainSSLCertificateRequest
	GetSSLPub() *string
	SetSecurityToken(v string) *SetVodDomainSSLCertificateRequest
	GetSecurityToken() *string
}

type SetVodDomainSSLCertificateRequest struct {
	// The ID of the certificate.
	//
	// example:
	//
	// 12342707
	CertId *int64 `json:"CertId,omitempty" xml:"CertId,omitempty"`
	// The name of the certificate.
	//
	// example:
	//
	// cert_name
	CertName *string `json:"CertName,omitempty" xml:"CertName,omitempty"`
	// The region of the certificate. Valid values:
	//
	// - **ap-southeast-1*	- (Singapore)
	//
	// - **cn-hangzhou*	- (Hangzhou)
	//
	// Default value: **cn-hangzhou**.
	//
	// example:
	//
	// cn-hangzhou
	CertRegion *string `json:"CertRegion,omitempty" xml:"CertRegion,omitempty"`
	// The type of the certificate. Valid values:
	//
	// - **upload**: an uploaded certificate.
	//
	// - **cas**: a certificate from SSL Certificates Service.
	//
	// example:
	//
	// cas
	CertType *string `json:"CertType,omitempty" xml:"CertType,omitempty"`
	// The accelerated domain name for ApsaraVideo VOD.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// Specifies whether to deliver the certificate in a canary release environment. Valid values: **staging**: delivers the certificate in a canary release environment. If you do not specify this parameter or specify any other value, the certificate is delivered in the production environment.
	//
	// example:
	//
	// staging
	Env     *string `json:"Env,omitempty" xml:"Env,omitempty"`
	OwnerId *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The content of the private key. This parameter is not required if the certificate is disabled. If you configure a certificate, you must specify the private key content.
	//
	// example:
	//
	// -----BEGIN PRIVATE KEY-----\nMIIEvAIBADANBgkqhkiG9w0BAQEFAASCBKYwggSiAgEAAoIBAQCTI3+RDPNXuToZ\nvOsti1KV907HoDttFIC8x9G0nGDpgmoIeh05b99JwH0c39VvSTxGGUfaT8fiBYyY\nWLN79x+5t0AZ3bXhh5yloOpnzGUPkyXtR3z9fYWmqHeR12e1EzNMVOzfTtygDVSr\n2XlaAk/9o7kPFVrVVXy5QVxip9mTsg3G1l2SYDAUmt+OVbCMEvFjUzfJCKjhWuhx\nTElp5KYJQJ9lxUlChNoBrnZ8XHAVal34vhepp9GzGq/ZpF4x0JtH****vDzhEh2B\ntHYahvSEYYrUvsMGf61GMt6grsLlzb76/Ftk4SlWlXMqsnRiCofucidMumCEfc3U\n4lzap2hZAgMBAAECggEAA6YLEySaMawQDOSWg9r7NakL6O8YHia2oQfG81a33/56\nBOMLT7nulGh7qcBCrYdoQVg95APbseb/kyUK8VlhzeQFiMaqzJCFccV9XozO2j2k\nwH8n8iy/SFBP47vO0GqNGHjYJVryJV1jQr4qMFFTnLdnPsChr53WsYzVfsRJBMyp\nQgk/iEWNnhqFkpeIAhtVN0CJkNNeFP3oYguNrK66+CnZdCCcx7fi7cdHL/dFgLrU\nEyoTNUz9HQLa2BzLiqQEPFrm/QYMjodI/fx9cfIBTeUy138PPvW/G0GTrJDvqFBM\n3QvbgfHdmOy+OAkQ5ymRV82OVee+BMcBIMkkx9o44QKBgQDHZOUraU1BAmBS8YpN\nOimIV3fKZwY9GTq3qr79ts5s7U0mc60CsS0PyMDIGgau19V3JFCgpnZ3KmDc7jTj\n9oGqSyjC8Y7bf6c76OUatzHjUWfLZbcmDvOwU3RQcYP1LUoVLSmmZnZZS8PlCyMH\nZnqWqnw302/n5NBVNTIcImK6OQKBgQC86ObjCipnLhbDVcDggxC4rqPyl8un4WkL\n5vQMCpuQnLLFDeNIWM3aOYalCC1kxbsNx4GrBAc1jgcX+v0q93bkzDoC5TFsjX2f\npinEqkk7qwyxPs2GysVqaK7aZ4tU/xzKVnE/sAI/d1H+yh3Mwxf8O+I5C3GCpKzq\nQMaDPGSfIQKBgG9HOLp8fxfb2qQPlw64eftUTU9RJeMtVF6yVPrFbfjOirL99b09\n4hcgA67pD3e+jqx6QOEXZZ/lr7881ZmvtfezEGGTbBXF7S/7Lvk06guiH9ocvxTn\nXUq3mH9Yirtm9iRRWyA5qKz3IrGOAJOdtqalKMQDJT32reoP0RJwgkbJAoGAV7kL\nZojU8f78AQ80Ns2GGUy3wzJsFvRclHNWBrVyUfACL/FoBrN+PAUUmlQ2yCHt39My\nSpjfRCZE8wTRRX+OzWZs1eVaUx9NI7LEmJe+1B91EGWqiRpmHCiqca89i2XAF9GW\nW02/bXtaLyfqOKir3axtO7Itrs4LoegchtqnmyECgYA26FQQ8O5QJ58IDkDwI2i2\nsMrn6/L/dvXefAOqWl4IdyH8liXxrPRZYxf0ETGr8CXtl/eCtJ3mAh+Zg4d6vrb4\n46zxQFpnxTc/Dd/D/xXFAHzQXQIfb9Y7GdkcX0zCsDtmMeAItLGRv1FkrFIqmEba\nP6YOYIQChNYsThsqCBeuPQ==\n-----END PRIVATE KEY-----
	SSLPri *string `json:"SSLPri,omitempty" xml:"SSLPri,omitempty"`
	// Specifies whether to enable the HTTPS certificate. Valid values:
	//
	// - **on**: enables the HTTPS certificate. When you set this parameter to on, you must also specify the certificate information. If you use your own certificate (CertType is set to **upload**), you must specify the certificate content in SSLPub, the private key in SSLPri, and the certificate name in CertName. If you use a certificate from SSL Certificates Service (CertType is set to **cas**), you must specify the certificate ID in CertId and the certificate name in CertName. If you enable the certificate but do not specify the certificate content, private key, or certificate name, the SSLPub.MissingParameter, SSLPri.MissingParameter, or CertName.MissingParameter error is returned.
	//
	// - **off**: disables the HTTPS certificate. When you set this parameter to off, you do not need to specify the certificate content.
	//
	// This parameter is required.
	//
	// example:
	//
	// off
	SSLProtocol *string `json:"SSLProtocol,omitempty" xml:"SSLProtocol,omitempty"`
	// The content of the security certificate. This parameter is not required if the certificate is disabled. If you configure a certificate, you must specify the certificate content.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE-----\nMIIDEDCCAfigAwIBAgIUOoPyVbbvlvQ4dw1dPCxDJAuwHBEwDQYJKoZIhvcNAQEL\nBQAwKDEUMBIGA1UEAwwLZXhhbXBsZS5jb20xEDAOBgNVBAoMB0V4YW1wbGUwHhcN\nMjYxMTE4MTEwOTA0WhcNMzYxMTE1MTEwOTA0WjAoMRQwEgYDVQQDDAtleGFtcGxl\nLmNvbTEQMA4GA1UECgwHRXhhbXBs****ASIwDQYJKoZIhvcNAQEBBQADggEPADCC\nAQoCggEBAJMjf5EM81e5Ohm86y2LUpX3TsegO20UgLzH0bScYOmCagh6HTlv30nA\nfRzf1W9JPEYZR9pPx+IFjJhYs3v3H7m3QBndteGHnKWg6mfMZQ+TJe1HfP19haao\nd5HXZ7UTM0xU7N9O3KANVKvZeVoCT/2juQ8VWtVVfLlBXGKn2ZOyDcbWXZJgMBSa\n345VsIwS8WNTN8kIqOFa6HFMSWnkpglAn2XFSUKE2gGudnxccBVqXfi+F6mn0bMa\nr9mkXjHQm0eIKSC8POESHYG0dhqG9IRhitS+wwZ/rUYy3qCuwuXNvvr8W2ThKVaV\ncyqydGIKh+5yJ0y6YIR9zdTiXNqnaFkCAwEAAaMyMDAwHQYDVR0OBBYEFDQCEckK\n4CKhjrDZX0ufCJec4QBWMA8GA1UdEwEB/wQFMAMBAf8wDQYJKoZIhvcNAQELBQAD\nggEBAGXCLfIQZ2BOtUMaY1qEbhXY6ht1H98+Cs8ysZA81XTIDVdLcFVVP5SwR5VB\nC1rjPsI1ymhTQufxbcucjU/L8BtNUFFDco4yB3JzoYRzzx+MNq5JpfWCi33YmfG9\nDPlLQRUMnS6cJzJVTd55+BFs89e4o7p+Y1tmNbX0pOucSGAkNfHsti9R6MMkKWUV\n27IDzYapeBGH3/ysEWyEGV8L8jkkrM4WxVpggPOjaOJhJ7qSZgG83UdykTfH/99F\nsC4keWOjDK3ODSxBG+deFlmc0twZRBLdJTi3VCLoghSc/zbbhejaMXBCQnzBf2pu\nnh4rPhWlJX1fL5rY161XV+a7cWQ=\n-----END CERTIFICATE-----
	SSLPub        *string `json:"SSLPub,omitempty" xml:"SSLPub,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s SetVodDomainSSLCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s SetVodDomainSSLCertificateRequest) GoString() string {
	return s.String()
}

func (s *SetVodDomainSSLCertificateRequest) GetCertId() *int64 {
	return s.CertId
}

func (s *SetVodDomainSSLCertificateRequest) GetCertName() *string {
	return s.CertName
}

func (s *SetVodDomainSSLCertificateRequest) GetCertRegion() *string {
	return s.CertRegion
}

func (s *SetVodDomainSSLCertificateRequest) GetCertType() *string {
	return s.CertType
}

func (s *SetVodDomainSSLCertificateRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *SetVodDomainSSLCertificateRequest) GetEnv() *string {
	return s.Env
}

func (s *SetVodDomainSSLCertificateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SetVodDomainSSLCertificateRequest) GetSSLPri() *string {
	return s.SSLPri
}

func (s *SetVodDomainSSLCertificateRequest) GetSSLProtocol() *string {
	return s.SSLProtocol
}

func (s *SetVodDomainSSLCertificateRequest) GetSSLPub() *string {
	return s.SSLPub
}

func (s *SetVodDomainSSLCertificateRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *SetVodDomainSSLCertificateRequest) SetCertId(v int64) *SetVodDomainSSLCertificateRequest {
	s.CertId = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetCertName(v string) *SetVodDomainSSLCertificateRequest {
	s.CertName = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetCertRegion(v string) *SetVodDomainSSLCertificateRequest {
	s.CertRegion = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetCertType(v string) *SetVodDomainSSLCertificateRequest {
	s.CertType = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetDomainName(v string) *SetVodDomainSSLCertificateRequest {
	s.DomainName = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetEnv(v string) *SetVodDomainSSLCertificateRequest {
	s.Env = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetOwnerId(v int64) *SetVodDomainSSLCertificateRequest {
	s.OwnerId = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetSSLPri(v string) *SetVodDomainSSLCertificateRequest {
	s.SSLPri = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetSSLProtocol(v string) *SetVodDomainSSLCertificateRequest {
	s.SSLProtocol = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetSSLPub(v string) *SetVodDomainSSLCertificateRequest {
	s.SSLPub = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) SetSecurityToken(v string) *SetVodDomainSSLCertificateRequest {
	s.SecurityToken = &v
	return s
}

func (s *SetVodDomainSSLCertificateRequest) Validate() error {
	return dara.Validate(s)
}
