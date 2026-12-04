// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSecurityPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCiphers(v []*string) *CreateSecurityPolicyRequest
	GetCiphers() []*string
	SetClientToken(v string) *CreateSecurityPolicyRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateSecurityPolicyRequest
	GetDryRun() *bool
	SetResourceGroupId(v string) *CreateSecurityPolicyRequest
	GetResourceGroupId() *string
	SetSecurityPolicyName(v string) *CreateSecurityPolicyRequest
	GetSecurityPolicyName() *string
	SetTLSVersions(v []*string) *CreateSecurityPolicyRequest
	GetTLSVersions() []*string
	SetTag(v []*CreateSecurityPolicyRequestTag) *CreateSecurityPolicyRequest
	GetTag() []*CreateSecurityPolicyRequestTag
}

type CreateSecurityPolicyRequest struct {
	// The list of supported cipher suites.
	//
	// This parameter is required.
	Ciphers []*string `json:"Ciphers,omitempty" xml:"Ciphers,omitempty" type:"Repeated"`
	// Ensures the idempotence of the request. You can generate the value on your client to ensure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request may be different.
	//
	// example:
	//
	// 593B0448-D13E-4C56-AC0D-FDF0F******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs only a dry run and does not create resources. The system checks whether required parameters are specified, the request format is valid, and service limits are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Policy Name of the security policy.
	//
	// Policy Name must be 2 to 128 characters in length. It must start with a letter, Chinese character, or digit, and can contain digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-secrity
	SecurityPolicyName *string `json:"SecurityPolicyName,omitempty" xml:"SecurityPolicyName,omitempty"`
	// The list of supported TLS protocol versions.
	//
	// This parameter is required.
	TLSVersions []*string `json:"TLSVersions,omitempty" xml:"TLSVersions,omitempty" type:"Repeated"`
	// The tags.
	Tag []*CreateSecurityPolicyRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateSecurityPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSecurityPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateSecurityPolicyRequest) GetCiphers() []*string {
	return s.Ciphers
}

func (s *CreateSecurityPolicyRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateSecurityPolicyRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateSecurityPolicyRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateSecurityPolicyRequest) GetSecurityPolicyName() *string {
	return s.SecurityPolicyName
}

func (s *CreateSecurityPolicyRequest) GetTLSVersions() []*string {
	return s.TLSVersions
}

func (s *CreateSecurityPolicyRequest) GetTag() []*CreateSecurityPolicyRequestTag {
	return s.Tag
}

func (s *CreateSecurityPolicyRequest) SetCiphers(v []*string) *CreateSecurityPolicyRequest {
	s.Ciphers = v
	return s
}

func (s *CreateSecurityPolicyRequest) SetClientToken(v string) *CreateSecurityPolicyRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateSecurityPolicyRequest) SetDryRun(v bool) *CreateSecurityPolicyRequest {
	s.DryRun = &v
	return s
}

func (s *CreateSecurityPolicyRequest) SetResourceGroupId(v string) *CreateSecurityPolicyRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateSecurityPolicyRequest) SetSecurityPolicyName(v string) *CreateSecurityPolicyRequest {
	s.SecurityPolicyName = &v
	return s
}

func (s *CreateSecurityPolicyRequest) SetTLSVersions(v []*string) *CreateSecurityPolicyRequest {
	s.TLSVersions = v
	return s
}

func (s *CreateSecurityPolicyRequest) SetTag(v []*CreateSecurityPolicyRequestTag) *CreateSecurityPolicyRequest {
	s.Tag = v
	return s
}

func (s *CreateSecurityPolicyRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateSecurityPolicyRequestTag struct {
	// The tag key. The key can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 128 characters in length. It cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateSecurityPolicyRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateSecurityPolicyRequestTag) GoString() string {
	return s.String()
}

func (s *CreateSecurityPolicyRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateSecurityPolicyRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateSecurityPolicyRequestTag) SetKey(v string) *CreateSecurityPolicyRequestTag {
	s.Key = &v
	return s
}

func (s *CreateSecurityPolicyRequestTag) SetValue(v string) *CreateSecurityPolicyRequestTag {
	s.Value = &v
	return s
}

func (s *CreateSecurityPolicyRequestTag) Validate() error {
	return dara.Validate(s)
}
