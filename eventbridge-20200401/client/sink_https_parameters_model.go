// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSinkHttpsParameters interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *SinkHttpsParametersBody) *SinkHttpsParameters
	GetBody() *SinkHttpsParametersBody
	SetMethod(v string) *SinkHttpsParameters
	GetMethod() *string
	SetNetworkType(v string) *SinkHttpsParameters
	GetNetworkType() *string
	SetSecurityGroupId(v string) *SinkHttpsParameters
	GetSecurityGroupId() *string
	SetTlsCaCertId(v *SinkHttpsParametersTlsCaCertId) *SinkHttpsParameters
	GetTlsCaCertId() *SinkHttpsParametersTlsCaCertId
	SetTlsClientCertId(v *SinkHttpsParametersTlsClientCertId) *SinkHttpsParameters
	GetTlsClientCertId() *SinkHttpsParametersTlsClientCertId
	SetTlsEnabled(v *SinkHttpsParametersTlsEnabled) *SinkHttpsParameters
	GetTlsEnabled() *SinkHttpsParametersTlsEnabled
	SetTlsProtocols(v *SinkHttpsParametersTlsProtocols) *SinkHttpsParameters
	GetTlsProtocols() *SinkHttpsParametersTlsProtocols
	SetTlsRoleName(v *SinkHttpsParametersTlsRoleName) *SinkHttpsParameters
	GetTlsRoleName() *SinkHttpsParametersTlsRoleName
	SetTlsVerifyHostname(v *SinkHttpsParametersTlsVerifyHostname) *SinkHttpsParameters
	GetTlsVerifyHostname() *SinkHttpsParametersTlsVerifyHostname
	SetToken(v string) *SinkHttpsParameters
	GetToken() *string
	SetURL(v *SinkHttpsParametersURL) *SinkHttpsParameters
	GetURL() *SinkHttpsParametersURL
	SetVSwitchIds(v string) *SinkHttpsParameters
	GetVSwitchIds() *string
	SetVpcId(v string) *SinkHttpsParameters
	GetVpcId() *string
}

type SinkHttpsParameters struct {
	// HTTP Body
	Body *SinkHttpsParametersBody `json:"Body,omitempty" xml:"Body,omitempty" type:"Struct"`
	// The HTTP method.
	//
	// example:
	//
	// POST
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// The network type. Valid values: PrivateNetwork and PublicNetwork.
	//
	// example:
	//
	// PublicNetwork
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The security group.
	//
	// example:
	//
	// sg-a1b2c3d4e5f6g7h8i9j0
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The ID of the CA trust certificate. This parameter is required when TLS is enabled. The ID refers to the CA certificate uploaded in Certificate Management Service (CAS). It is used to verify the validity of the HTTPS server certificate and prevent man-in-the-middle attacks.
	//
	// example:
	//
	// {"Value":"1234567-cn-hangzhou","Form":"CONSTANT"}
	TlsCaCertId *SinkHttpsParametersTlsCaCertId `json:"TlsCaCertId,omitempty" xml:"TlsCaCertId,omitempty" type:"Struct"`
	// The ID of the client certificate. This parameter is required for mutual TLS (mTLS) authentication. The ID refers to the client certificate uploaded in CAS. After this parameter is configured, mTLS authentication is enabled, and the HTTPS server verifies the identity of the client.
	//
	// example:
	//
	// {"Value":"7654321-cn-hangzhou","Form":"CONSTANT"}
	TlsClientCertId *SinkHttpsParametersTlsClientCertId `json:"TlsClientCertId,omitempty" xml:"TlsClientCertId,omitempty" type:"Struct"`
	// Specifies whether to enable custom TLS configuration. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// If enabled, you can configure one-way or mutual TLS (mTLS) authentication by using TlsCaCertId and TlsClientCertId.
	//
	// example:
	//
	// {"Value":"true","Form":"CONSTANT"}
	TlsEnabled *SinkHttpsParametersTlsEnabled `json:"TlsEnabled,omitempty" xml:"TlsEnabled,omitempty" type:"Struct"`
	// The allowed TLS TLS versions. Separate multiple versions with commas (,). If this parameter is not specified, the default TLS versions of the server are used.
	//
	// example:
	//
	// {"Value":"TLSv1.2,TLSv1.3","Form":"CONSTANT"}
	TlsProtocols *SinkHttpsParametersTlsProtocols `json:"TlsProtocols,omitempty" xml:"TlsProtocols,omitempty" type:"Struct"`
	// The name of the RAM role. This role provides authorization for the event bus EventBridge to read the certificate content in CAS. You must create the role in the Resource Access Management (RAM) console and update the Settings to set the trusted service to the event bus.
	//
	// example:
	//
	// {"Value":"AliyunEventBridgeAccessingCASRole","Form":"CONSTANT"}
	TlsRoleName *SinkHttpsParametersTlsRoleName `json:"TlsRoleName,omitempty" xml:"TlsRoleName,omitempty" type:"Struct"`
	// Specifies whether to verify the hostname in the server certificate. Valid values:
	//
	// - true: Verified.
	//
	// - false: Not verified.
	//
	// Default value: true.
	//
	// example:
	//
	// {"Value":"true","Form":"CONSTANT"}
	TlsVerifyHostname *SinkHttpsParametersTlsVerifyHostname `json:"TlsVerifyHostname,omitempty" xml:"TlsVerifyHostname,omitempty" type:"Struct"`
	// HTTP Token
	//
	// example:
	//
	// token-****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
	// The HTTP/HTTPS URL.
	URL *SinkHttpsParametersURL `json:"URL,omitempty" xml:"URL,omitempty" type:"Struct"`
	// The vSwitch IDs.
	//
	// example:
	//
	// vsw-a1b2c3d4e5f6g7h8i9j0k
	VSwitchIds *string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty"`
	// vpc ID
	//
	// example:
	//
	// vpc-a1b2c3d4e5f6g7h8i9j0k
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s SinkHttpsParameters) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParameters) GoString() string {
	return s.String()
}

func (s *SinkHttpsParameters) GetBody() *SinkHttpsParametersBody {
	return s.Body
}

func (s *SinkHttpsParameters) GetMethod() *string {
	return s.Method
}

func (s *SinkHttpsParameters) GetNetworkType() *string {
	return s.NetworkType
}

func (s *SinkHttpsParameters) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *SinkHttpsParameters) GetTlsCaCertId() *SinkHttpsParametersTlsCaCertId {
	return s.TlsCaCertId
}

func (s *SinkHttpsParameters) GetTlsClientCertId() *SinkHttpsParametersTlsClientCertId {
	return s.TlsClientCertId
}

func (s *SinkHttpsParameters) GetTlsEnabled() *SinkHttpsParametersTlsEnabled {
	return s.TlsEnabled
}

func (s *SinkHttpsParameters) GetTlsProtocols() *SinkHttpsParametersTlsProtocols {
	return s.TlsProtocols
}

func (s *SinkHttpsParameters) GetTlsRoleName() *SinkHttpsParametersTlsRoleName {
	return s.TlsRoleName
}

func (s *SinkHttpsParameters) GetTlsVerifyHostname() *SinkHttpsParametersTlsVerifyHostname {
	return s.TlsVerifyHostname
}

func (s *SinkHttpsParameters) GetToken() *string {
	return s.Token
}

func (s *SinkHttpsParameters) GetURL() *SinkHttpsParametersURL {
	return s.URL
}

func (s *SinkHttpsParameters) GetVSwitchIds() *string {
	return s.VSwitchIds
}

func (s *SinkHttpsParameters) GetVpcId() *string {
	return s.VpcId
}

func (s *SinkHttpsParameters) SetBody(v *SinkHttpsParametersBody) *SinkHttpsParameters {
	s.Body = v
	return s
}

func (s *SinkHttpsParameters) SetMethod(v string) *SinkHttpsParameters {
	s.Method = &v
	return s
}

func (s *SinkHttpsParameters) SetNetworkType(v string) *SinkHttpsParameters {
	s.NetworkType = &v
	return s
}

func (s *SinkHttpsParameters) SetSecurityGroupId(v string) *SinkHttpsParameters {
	s.SecurityGroupId = &v
	return s
}

func (s *SinkHttpsParameters) SetTlsCaCertId(v *SinkHttpsParametersTlsCaCertId) *SinkHttpsParameters {
	s.TlsCaCertId = v
	return s
}

func (s *SinkHttpsParameters) SetTlsClientCertId(v *SinkHttpsParametersTlsClientCertId) *SinkHttpsParameters {
	s.TlsClientCertId = v
	return s
}

func (s *SinkHttpsParameters) SetTlsEnabled(v *SinkHttpsParametersTlsEnabled) *SinkHttpsParameters {
	s.TlsEnabled = v
	return s
}

func (s *SinkHttpsParameters) SetTlsProtocols(v *SinkHttpsParametersTlsProtocols) *SinkHttpsParameters {
	s.TlsProtocols = v
	return s
}

func (s *SinkHttpsParameters) SetTlsRoleName(v *SinkHttpsParametersTlsRoleName) *SinkHttpsParameters {
	s.TlsRoleName = v
	return s
}

func (s *SinkHttpsParameters) SetTlsVerifyHostname(v *SinkHttpsParametersTlsVerifyHostname) *SinkHttpsParameters {
	s.TlsVerifyHostname = v
	return s
}

func (s *SinkHttpsParameters) SetToken(v string) *SinkHttpsParameters {
	s.Token = &v
	return s
}

func (s *SinkHttpsParameters) SetURL(v *SinkHttpsParametersURL) *SinkHttpsParameters {
	s.URL = v
	return s
}

func (s *SinkHttpsParameters) SetVSwitchIds(v string) *SinkHttpsParameters {
	s.VSwitchIds = &v
	return s
}

func (s *SinkHttpsParameters) SetVpcId(v string) *SinkHttpsParameters {
	s.VpcId = &v
	return s
}

func (s *SinkHttpsParameters) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	if s.TlsCaCertId != nil {
		if err := s.TlsCaCertId.Validate(); err != nil {
			return err
		}
	}
	if s.TlsClientCertId != nil {
		if err := s.TlsClientCertId.Validate(); err != nil {
			return err
		}
	}
	if s.TlsEnabled != nil {
		if err := s.TlsEnabled.Validate(); err != nil {
			return err
		}
	}
	if s.TlsProtocols != nil {
		if err := s.TlsProtocols.Validate(); err != nil {
			return err
		}
	}
	if s.TlsRoleName != nil {
		if err := s.TlsRoleName.Validate(); err != nil {
			return err
		}
	}
	if s.TlsVerifyHostname != nil {
		if err := s.TlsVerifyHostname.Validate(); err != nil {
			return err
		}
	}
	if s.URL != nil {
		if err := s.URL.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SinkHttpsParametersBody struct {
	// Form
	//
	// example:
	//
	// TEMPLATE
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// Template
	//
	// example:
	//
	// {"message":"${message}"}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// Value
	//
	// example:
	//
	// {"message":"$.data.message"}
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersBody) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersBody) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersBody) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersBody) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersBody) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersBody) SetForm(v string) *SinkHttpsParametersBody {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersBody) SetTemplate(v string) *SinkHttpsParametersBody {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersBody) SetValue(v string) *SinkHttpsParametersBody {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersBody) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsCaCertId struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsCaCertId}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify the ID of the CA certificate in CAS.
	//
	// example:
	//
	// 1234567-cn-hangzhou
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsCaCertId) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsCaCertId) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsCaCertId) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsCaCertId) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsCaCertId) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsCaCertId) SetForm(v string) *SinkHttpsParametersTlsCaCertId {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsCaCertId) SetTemplate(v string) *SinkHttpsParametersTlsCaCertId {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsCaCertId) SetValue(v string) *SinkHttpsParametersTlsCaCertId {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsCaCertId) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsClientCertId struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsClientCertId}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify the ID of the client certificate in CAS.
	//
	// example:
	//
	// 7654321-cn-hangzhou
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsClientCertId) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsClientCertId) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsClientCertId) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsClientCertId) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsClientCertId) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsClientCertId) SetForm(v string) *SinkHttpsParametersTlsClientCertId {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsClientCertId) SetTemplate(v string) *SinkHttpsParametersTlsClientCertId {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsClientCertId) SetValue(v string) *SinkHttpsParametersTlsClientCertId {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsClientCertId) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsEnabled struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsEnabled}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify whether to enable TLS. Valid values: true and false.
	//
	// example:
	//
	// true
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsEnabled) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsEnabled) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsEnabled) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsEnabled) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsEnabled) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsEnabled) SetForm(v string) *SinkHttpsParametersTlsEnabled {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsEnabled) SetTemplate(v string) *SinkHttpsParametersTlsEnabled {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsEnabled) SetValue(v string) *SinkHttpsParametersTlsEnabled {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsEnabled) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsProtocols struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsProtocols}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify the allowed TLS protocol versions. Separate multiple versions with commas (,).
	//
	// example:
	//
	// TLSv1.2,TLSv1.3
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsProtocols) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsProtocols) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsProtocols) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsProtocols) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsProtocols) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsProtocols) SetForm(v string) *SinkHttpsParametersTlsProtocols {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsProtocols) SetTemplate(v string) *SinkHttpsParametersTlsProtocols {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsProtocols) SetValue(v string) *SinkHttpsParametersTlsProtocols {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsProtocols) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsRoleName struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsRoleName}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify the name of the RAM role.
	//
	// example:
	//
	// AliyunEventBridgeAccessingCASRole
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsRoleName) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsRoleName) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsRoleName) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsRoleName) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsRoleName) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsRoleName) SetForm(v string) *SinkHttpsParametersTlsRoleName {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsRoleName) SetTemplate(v string) *SinkHttpsParametersTlsRoleName {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsRoleName) SetValue(v string) *SinkHttpsParametersTlsRoleName {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsRoleName) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersTlsVerifyHostname struct {
	// The method used to generate the parameter value. Valid values:
	//
	// - CONSTANT: Constant.
	//
	// - JSONPATH: Extracted from the event content.
	//
	// - TEMPLATE: Template.
	//
	// Default value: CONSTANT.
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// The template content. This parameter is required when Form is set to TEMPLATE.
	//
	// example:
	//
	// ${tlsVerifyHostname}
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The parameter value. Specify whether to verify the hostname in the server certificate. Valid values: true and false.
	//
	// example:
	//
	// true
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersTlsVerifyHostname) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersTlsVerifyHostname) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersTlsVerifyHostname) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersTlsVerifyHostname) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersTlsVerifyHostname) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersTlsVerifyHostname) SetForm(v string) *SinkHttpsParametersTlsVerifyHostname {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersTlsVerifyHostname) SetTemplate(v string) *SinkHttpsParametersTlsVerifyHostname {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersTlsVerifyHostname) SetValue(v string) *SinkHttpsParametersTlsVerifyHostname {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersTlsVerifyHostname) Validate() error {
	return dara.Validate(s)
}

type SinkHttpsParametersURL struct {
	// Form
	//
	// example:
	//
	// CONSTANT
	Form *string `json:"Form,omitempty" xml:"Form,omitempty"`
	// Template
	//
	// example:
	//
	// https://${host}/events
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// Value
	//
	// example:
	//
	// https://example.com/events
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s SinkHttpsParametersURL) String() string {
	return dara.Prettify(s)
}

func (s SinkHttpsParametersURL) GoString() string {
	return s.String()
}

func (s *SinkHttpsParametersURL) GetForm() *string {
	return s.Form
}

func (s *SinkHttpsParametersURL) GetTemplate() *string {
	return s.Template
}

func (s *SinkHttpsParametersURL) GetValue() *string {
	return s.Value
}

func (s *SinkHttpsParametersURL) SetForm(v string) *SinkHttpsParametersURL {
	s.Form = &v
	return s
}

func (s *SinkHttpsParametersURL) SetTemplate(v string) *SinkHttpsParametersURL {
	s.Template = &v
	return s
}

func (s *SinkHttpsParametersURL) SetValue(v string) *SinkHttpsParametersURL {
	s.Value = &v
	return s
}

func (s *SinkHttpsParametersURL) Validate() error {
	return dara.Validate(s)
}
