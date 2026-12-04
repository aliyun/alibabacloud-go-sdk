// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSecurityPolicyAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCiphers(v []*string) *UpdateSecurityPolicyAttributeRequest
	GetCiphers() []*string
	SetClientToken(v string) *UpdateSecurityPolicyAttributeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateSecurityPolicyAttributeRequest
	GetDryRun() *bool
	SetSecurityPolicyId(v string) *UpdateSecurityPolicyAttributeRequest
	GetSecurityPolicyId() *string
	SetSecurityPolicyName(v string) *UpdateSecurityPolicyAttributeRequest
	GetSecurityPolicyName() *string
	SetTLSVersions(v []*string) *UpdateSecurityPolicyAttributeRequest
	GetTLSVersions() []*string
}

type UpdateSecurityPolicyAttributeRequest struct {
	// The list of supported cipher suites.
	Ciphers []*string `json:"Ciphers,omitempty" xml:"Ciphers,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the value from your client. Make sure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 593B0448-D13E-4C56-AC0D-FDF0F******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs only a dry run and does not update the security policy attributes. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the actual request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the security policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// sp-n0kn923****
	SecurityPolicyId *string `json:"SecurityPolicyId,omitempty" xml:"SecurityPolicyId,omitempty"`
	// Policy Name of the security policy.
	//
	// Policy Name must be 2 to 128 characters in length, and can contain letters, digits, periods (.), underscores (_), hyphens (-), and spaces. It must start with a letter, Chinese character, or digit.
	//
	// example:
	//
	// test-secrity
	SecurityPolicyName *string `json:"SecurityPolicyName,omitempty" xml:"SecurityPolicyName,omitempty"`
	// The list of supported TLS protocol versions.
	TLSVersions []*string `json:"TLSVersions,omitempty" xml:"TLSVersions,omitempty" type:"Repeated"`
}

func (s UpdateSecurityPolicyAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSecurityPolicyAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateSecurityPolicyAttributeRequest) GetCiphers() []*string {
	return s.Ciphers
}

func (s *UpdateSecurityPolicyAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateSecurityPolicyAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateSecurityPolicyAttributeRequest) GetSecurityPolicyId() *string {
	return s.SecurityPolicyId
}

func (s *UpdateSecurityPolicyAttributeRequest) GetSecurityPolicyName() *string {
	return s.SecurityPolicyName
}

func (s *UpdateSecurityPolicyAttributeRequest) GetTLSVersions() []*string {
	return s.TLSVersions
}

func (s *UpdateSecurityPolicyAttributeRequest) SetCiphers(v []*string) *UpdateSecurityPolicyAttributeRequest {
	s.Ciphers = v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) SetClientToken(v string) *UpdateSecurityPolicyAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) SetDryRun(v bool) *UpdateSecurityPolicyAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) SetSecurityPolicyId(v string) *UpdateSecurityPolicyAttributeRequest {
	s.SecurityPolicyId = &v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) SetSecurityPolicyName(v string) *UpdateSecurityPolicyAttributeRequest {
	s.SecurityPolicyName = &v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) SetTLSVersions(v []*string) *UpdateSecurityPolicyAttributeRequest {
	s.TLSVersions = v
	return s
}

func (s *UpdateSecurityPolicyAttributeRequest) Validate() error {
	return dara.Validate(s)
}
