// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInstallMcpMarketItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *InstallMcpMarketItemRequestBody) *InstallMcpMarketItemRequest
	GetBody() *InstallMcpMarketItemRequestBody
	SetClientToken(v string) *InstallMcpMarketItemRequest
	GetClientToken() *string
	SetTemplateVersion(v string) *InstallMcpMarketItemRequest
	GetTemplateVersion() *string
}

type InstallMcpMarketItemRequest struct {
	// The MCP configuration submitted when you install the template. The configuration must comply with the input schema of the template.
	Body *InstallMcpMarketItemRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The reserved query request identifier. The current console backend does not read this parameter and does not provide idempotency guarantees such as deduplication or restoration of the original processing result based on this identifier.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The template version to install. You can query the version by calling GetMcpMarketItem.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.0.0
	TemplateVersion *string `json:"templateVersion,omitempty" xml:"templateVersion,omitempty"`
}

func (s InstallMcpMarketItemRequest) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequest) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequest) GetBody() *InstallMcpMarketItemRequestBody {
	return s.Body
}

func (s *InstallMcpMarketItemRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *InstallMcpMarketItemRequest) GetTemplateVersion() *string {
	return s.TemplateVersion
}

func (s *InstallMcpMarketItemRequest) SetBody(v *InstallMcpMarketItemRequestBody) *InstallMcpMarketItemRequest {
	s.Body = v
	return s
}

func (s *InstallMcpMarketItemRequest) SetClientToken(v string) *InstallMcpMarketItemRequest {
	s.ClientToken = &v
	return s
}

func (s *InstallMcpMarketItemRequest) SetTemplateVersion(v string) *InstallMcpMarketItemRequest {
	s.TemplateVersion = &v
	return s
}

func (s *InstallMcpMarketItemRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBody struct {
	// The list of remote MCP service addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The authentication configuration of the MCP service.
	Auth *InstallMcpMarketItemRequestBodyAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The custom tags. Multiple tags are supported. The custom tags are merged and deduplicated with the fixed tags of the template.
	CustomTags []*string `json:"customTags,omitempty" xml:"customTags,omitempty" type:"Repeated"`
	// The deployment configuration for code-deployed MCP.
	DeploymentConfig *InstallMcpMarketItemRequestBodyDeploymentConfig `json:"deploymentConfig,omitempty" xml:"deploymentConfig,omitempty" type:"Struct"`
	// The description of the MCP service.
	//
	// example:
	//
	// MCP service used to query the knowledge base
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The MCP service name.
	//
	// example:
	//
	// my-mcp-server
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The MCP protocol.
	//
	// example:
	//
	// StreamableHTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The OpenAPI configuration used for HTTP-to-MCP, represented as a JSON string.
	//
	// example:
	//
	// {"openapi":"3.0.3","info":{"title":"Knowledge API","version":"1.0.0"},"paths":{}}
	SwaggerConfig *string `json:"swaggerConfig,omitempty" xml:"swaggerConfig,omitempty"`
	// The type of the MCP service. Valid values: DIRECT_PROXY (direct proxy), HTTP_TO_MCP (HTTP-to-MCP), and CODE_PACKAGE (code deployment).
	//
	// example:
	//
	// CODE_PACKAGE
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s InstallMcpMarketItemRequestBody) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBody) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBody) GetAddresses() []*string {
	return s.Addresses
}

func (s *InstallMcpMarketItemRequestBody) GetAuth() *InstallMcpMarketItemRequestBodyAuth {
	return s.Auth
}

func (s *InstallMcpMarketItemRequestBody) GetCustomTags() []*string {
	return s.CustomTags
}

func (s *InstallMcpMarketItemRequestBody) GetDeploymentConfig() *InstallMcpMarketItemRequestBodyDeploymentConfig {
	return s.DeploymentConfig
}

func (s *InstallMcpMarketItemRequestBody) GetDescription() *string {
	return s.Description
}

func (s *InstallMcpMarketItemRequestBody) GetName() *string {
	return s.Name
}

func (s *InstallMcpMarketItemRequestBody) GetProtocol() *string {
	return s.Protocol
}

func (s *InstallMcpMarketItemRequestBody) GetSwaggerConfig() *string {
	return s.SwaggerConfig
}

func (s *InstallMcpMarketItemRequestBody) GetType() *string {
	return s.Type
}

func (s *InstallMcpMarketItemRequestBody) SetAddresses(v []*string) *InstallMcpMarketItemRequestBody {
	s.Addresses = v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetAuth(v *InstallMcpMarketItemRequestBodyAuth) *InstallMcpMarketItemRequestBody {
	s.Auth = v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetCustomTags(v []*string) *InstallMcpMarketItemRequestBody {
	s.CustomTags = v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetDeploymentConfig(v *InstallMcpMarketItemRequestBodyDeploymentConfig) *InstallMcpMarketItemRequestBody {
	s.DeploymentConfig = v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetDescription(v string) *InstallMcpMarketItemRequestBody {
	s.Description = &v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetName(v string) *InstallMcpMarketItemRequestBody {
	s.Name = &v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetProtocol(v string) *InstallMcpMarketItemRequestBody {
	s.Protocol = &v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetSwaggerConfig(v string) *InstallMcpMarketItemRequestBody {
	s.SwaggerConfig = &v
	return s
}

func (s *InstallMcpMarketItemRequestBody) SetType(v string) *InstallMcpMarketItemRequestBody {
	s.Type = &v
	return s
}

func (s *InstallMcpMarketItemRequestBody) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	if s.DeploymentConfig != nil {
		if err := s.DeploymentConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyAuth struct {
	// The backend authentication configuration for the direct proxy.
	DirectProxy *InstallMcpMarketItemRequestBodyAuthDirectProxy `json:"directProxy,omitempty" xml:"directProxy,omitempty" type:"Struct"`
	// Specifies whether to enable the configuration.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The list of backend authentication configurations for HTTP-to-MCP.
	HttpToMcp []*InstallMcpMarketItemRequestBodyAuthHttpToMcp `json:"httpToMcp,omitempty" xml:"httpToMcp,omitempty" type:"Repeated"`
}

func (s InstallMcpMarketItemRequestBodyAuth) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyAuth) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyAuth) GetDirectProxy() *InstallMcpMarketItemRequestBodyAuthDirectProxy {
	return s.DirectProxy
}

func (s *InstallMcpMarketItemRequestBodyAuth) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyAuth) GetHttpToMcp() []*InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	return s.HttpToMcp
}

func (s *InstallMcpMarketItemRequestBodyAuth) SetDirectProxy(v *InstallMcpMarketItemRequestBodyAuthDirectProxy) *InstallMcpMarketItemRequestBodyAuth {
	s.DirectProxy = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuth) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyAuth {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuth) SetHttpToMcp(v []*InstallMcpMarketItemRequestBodyAuthHttpToMcp) *InstallMcpMarketItemRequestBodyAuth {
	s.HttpToMcp = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuth) Validate() error {
	if s.DirectProxy != nil {
		if err := s.DirectProxy.Validate(); err != nil {
			return err
		}
	}
	if s.HttpToMcp != nil {
		for _, item := range s.HttpToMcp {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyAuthDirectProxy struct {
	// The name of the backend authentication request header.
	//
	// example:
	//
	// Authorization
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The value of the backend authentication request header.
	//
	// example:
	//
	// example-api-key
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyAuthDirectProxy) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyAuthDirectProxy) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyAuthDirectProxy) GetName() *string {
	return s.Name
}

func (s *InstallMcpMarketItemRequestBodyAuthDirectProxy) GetValue() *string {
	return s.Value
}

func (s *InstallMcpMarketItemRequestBodyAuthDirectProxy) SetName(v string) *InstallMcpMarketItemRequestBodyAuthDirectProxy {
	s.Name = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthDirectProxy) SetValue(v string) *InstallMcpMarketItemRequestBodyAuthDirectProxy {
	s.Value = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthDirectProxy) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyAuthHttpToMcp struct {
	// The credential for backend authentication.
	//
	// example:
	//
	// example-api-key
	Credential *string `json:"credential,omitempty" xml:"credential,omitempty"`
	// The ID of the backend authentication configuration.
	//
	// example:
	//
	// api-key-auth
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the API key parameter.
	//
	// example:
	//
	// X-API-Key
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The position where the API key is passed.
	//
	// example:
	//
	// header
	Position *string `json:"position,omitempty" xml:"position,omitempty"`
	// The type of backend authentication.
	//
	// example:
	//
	// apiKey
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyAuthHttpToMcp) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyAuthHttpToMcp) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) GetCredential() *string {
	return s.Credential
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) GetId() *string {
	return s.Id
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) GetName() *string {
	return s.Name
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) GetPosition() *string {
	return s.Position
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) GetType() *string {
	return s.Type
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) SetCredential(v string) *InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	s.Credential = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) SetId(v string) *InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	s.Id = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) SetName(v string) *InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	s.Name = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) SetPosition(v string) *InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	s.Position = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) SetType(v string) *InstallMcpMarketItemRequestBodyAuthHttpToMcp {
	s.Type = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyAuthHttpToMcp) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfig struct {
	// Deprecated
	//
	// The MCP entry point access control.
	AccessControl *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl `json:"accessControl,omitempty" xml:"accessControl,omitempty" type:"Struct"`
	// The agent identity configuration.
	AgentIdentityConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration `json:"agentIdentityConfiguration,omitempty" xml:"agentIdentityConfiguration,omitempty" type:"Struct"`
	// The artifact type. Code indicates a ZIP code package, and Container indicates a custom container.
	//
	// example:
	//
	// Code
	ArtifactType *string `json:"artifactType,omitempty" xml:"artifactType,omitempty"`
	// The code package configuration.
	CodeConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration `json:"codeConfiguration,omitempty" xml:"codeConfiguration,omitempty" type:"Struct"`
	// The custom container configuration.
	ContainerConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration `json:"containerConfiguration,omitempty" xml:"containerConfiguration,omitempty" type:"Struct"`
	// The hook configuration.
	HookConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration `json:"hookConfiguration,omitempty" xml:"hookConfiguration,omitempty" type:"Struct"`
	// The log configuration.
	LogConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration `json:"logConfiguration,omitempty" xml:"logConfiguration,omitempty" type:"Struct"`
	// The MCP session configuration.
	McpConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration `json:"mcpConfiguration,omitempty" xml:"mcpConfiguration,omitempty" type:"Struct"`
	// The NAS storage configuration.
	NasConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration `json:"nasConfiguration,omitempty" xml:"nasConfiguration,omitempty" type:"Struct"`
	// The network configuration.
	NetworkConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration `json:"networkConfiguration,omitempty" xml:"networkConfiguration,omitempty" type:"Struct"`
	// The OSS mount configuration.
	OssMountConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration `json:"ossMountConfiguration,omitempty" xml:"ossMountConfiguration,omitempty" type:"Struct"`
	// The parameter transformation and result enhancement configuration.
	ParameterTransformConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration `json:"parameterTransformConfiguration,omitempty" xml:"parameterTransformConfiguration,omitempty" type:"Struct"`
	// The MCP proxy configuration.
	ProxyConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration `json:"proxyConfiguration,omitempty" xml:"proxyConfiguration,omitempty" type:"Struct"`
	// The runtime and resource configuration.
	RuntimeConfiguration *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration `json:"runtimeConfiguration,omitempty" xml:"runtimeConfiguration,omitempty" type:"Struct"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfig) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfig) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetAccessControl() *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl {
	return s.AccessControl
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetAgentIdentityConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration {
	return s.AgentIdentityConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetArtifactType() *string {
	return s.ArtifactType
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetCodeConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	return s.CodeConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetContainerConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	return s.ContainerConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetHookConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration {
	return s.HookConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetLogConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	return s.LogConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetMcpConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	return s.McpConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetNasConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration {
	return s.NasConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetNetworkConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration {
	return s.NetworkConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetOssMountConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration {
	return s.OssMountConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetParameterTransformConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration {
	return s.ParameterTransformConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetProxyConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration {
	return s.ProxyConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) GetRuntimeConfiguration() *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	return s.RuntimeConfiguration
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetAccessControl(v *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.AccessControl = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetAgentIdentityConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.AgentIdentityConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetArtifactType(v string) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.ArtifactType = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetCodeConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.CodeConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetContainerConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.ContainerConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetHookConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.HookConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetLogConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.LogConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetMcpConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.McpConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetNasConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.NasConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetNetworkConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.NetworkConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetOssMountConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.OssMountConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetParameterTransformConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.ParameterTransformConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetProxyConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.ProxyConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) SetRuntimeConfiguration(v *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) *InstallMcpMarketItemRequestBodyDeploymentConfig {
	s.RuntimeConfiguration = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfig) Validate() error {
	if s.AccessControl != nil {
		if err := s.AccessControl.Validate(); err != nil {
			return err
		}
	}
	if s.AgentIdentityConfiguration != nil {
		if err := s.AgentIdentityConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.CodeConfiguration != nil {
		if err := s.CodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ContainerConfiguration != nil {
		if err := s.ContainerConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.HookConfiguration != nil {
		if err := s.HookConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.LogConfiguration != nil {
		if err := s.LogConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.McpConfiguration != nil {
		if err := s.McpConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.NasConfiguration != nil {
		if err := s.NasConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkConfiguration != nil {
		if err := s.NetworkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.OssMountConfiguration != nil {
		if err := s.OssMountConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ParameterTransformConfiguration != nil {
		if err := s.ParameterTransformConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ProxyConfiguration != nil {
		if err := s.ProxyConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.RuntimeConfiguration != nil {
		if err := s.RuntimeConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl struct {
	// Deprecated
	//
	// References an AgentCore credential when mode is set to CREDENTIAL.
	//
	// example:
	//
	// credential-id
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
	// Deprecated
	//
	// Specifies whether to enable entry point access control.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Deprecated
	//
	// ANONYMOUS indicates anonymous access. CREDENTIAL indicates that AgentCore access credentials are used.
	//
	// example:
	//
	// CREDENTIAL
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) GetCredentialId() *string {
	return s.CredentialId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) GetMode() *string {
	return s.Mode
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) SetCredentialId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl {
	s.CredentialId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) SetMode(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl {
	s.Mode = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAccessControl) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration struct {
	// Specifies whether to enable authorization.
	AuthorizationEnabled *bool `json:"authorizationEnabled,omitempty" xml:"authorizationEnabled,omitempty"`
	// The ARN of the credential provider.
	//
	// example:
	//
	// acs:agentidentity:cn-hangzhou:1234567890123456:provider/example
	CredentialProviderArn *string `json:"credentialProviderArn,omitempty" xml:"credentialProviderArn,omitempty"`
	// The type of the credential provider.
	//
	// example:
	//
	// oauth2
	CredentialProviderType *string `json:"credentialProviderType,omitempty" xml:"credentialProviderType,omitempty"`
	// Specifies whether to enable agent identity.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) GetAuthorizationEnabled() *bool {
	return s.AuthorizationEnabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderArn() *string {
	return s.CredentialProviderArn
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderType() *string {
	return s.CredentialProviderType
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) SetAuthorizationEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration {
	s.AuthorizationEnabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderArn(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderArn = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderType(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderType = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigAgentIdentityConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration struct {
	// The temporary code package token returned by GetMcpCodePackageUploadUrl. It is used to create a code deployment after a presigned upload is completed. This parameter and CodePackageUrl are mutually exclusive.
	//
	// example:
	//
	// upload-token
	CodePackageToken *string `json:"codePackageToken,omitempty" xml:"codePackageToken,omitempty"`
	// The public Alibaba Cloud OSS HTTP or HTTPS URL that can be directly passed when creating a code deployment. This parameter and CodePackageToken are mutually exclusive. This parameter is supported only by CreateMcp, and is not supported for update and query operations.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/server.zip
	CodePackageUrl *string `json:"codePackageUrl,omitempty" xml:"codePackageUrl,omitempty"`
	// The complete startup command, passed sequentially by parameter boundaries. For example, when using supergateway to start a stdio MCP, pass supergateway, --stdio, the complete subcommand, and the remaining parameters.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The runtime environment for the code package. Valid values: python3.13, nodejs22, and java17.
	//
	// example:
	//
	// python3.13
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The name of the OSS bucket that belongs to the current Alibaba Cloud account, is in the same region as the workspace, and starts with agentcore-. This matches the default oss:GetObject authorization scope of AliyunServiceRoleForAgentCore. You must provide this parameter together with ossObjectName. This parameter is mutually exclusive with codePackageToken and codePackageUrl. Function Compute directly pulls the package for deployment, and the platform does not retain a copy.
	//
	// example:
	//
	// agentcore-my-bucket-hz
	OssBucketName *string `json:"ossBucketName,omitempty" xml:"ossBucketName,omitempty"`
	// The relative object key of the ZIP code package in the customer-owned OSS bucket in the same region. The key must end with .zip and cannot start with / or \. You must provide this parameter together with ossBucketName.
	//
	// example:
	//
	// mcp/releases/server-v1.zip
	OssObjectName *string `json:"ossObjectName,omitempty" xml:"ossObjectName,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetCodePackageToken() *string {
	return s.CodePackageToken
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetCodePackageUrl() *string {
	return s.CodePackageUrl
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetLanguage() *string {
	return s.Language
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) GetOssObjectName() *string {
	return s.OssObjectName
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetCodePackageToken(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.CodePackageToken = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetCodePackageUrl(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.CodePackageUrl = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetCommand(v []*string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.Command = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetLanguage(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.Language = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetOssBucketName(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.OssBucketName = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) SetOssObjectName(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration {
	s.OssObjectName = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigCodeConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration struct {
	// The ID of the ACR instance.
	//
	// example:
	//
	// cri-example
	AcrInstanceId *string `json:"acrInstanceId,omitempty" xml:"acrInstanceId,omitempty"`
	// The startup command.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The entrypoint arguments for the container.
	Entrypoint []*string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty" type:"Repeated"`
	// The URL of the container image.
	//
	// example:
	//
	// registry.cn-hangzhou.aliyuncs.com/example/mcp:1.0.0
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The type of the image registry.
	//
	// example:
	//
	// ACR
	ImageRegistryType *string `json:"imageRegistryType,omitempty" xml:"imageRegistryType,omitempty"`
	// The MCP runtime mode. Custom containers must currently expose the standard MCP themselves. Set this parameter to SELF_HOSTED.
	//
	// example:
	//
	// SELF_HOSTED
	McpRuntimeMode *string `json:"mcpRuntimeMode,omitempty" xml:"mcpRuntimeMode,omitempty"`
	// The custom image registry configuration. This parameter takes effect only when ImageRegistryType is set to CUSTOM. It is used to configure image pull authentication, TLS certificate verification, and the private network for image pulling.
	RegistryConfig *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig `json:"registryConfig,omitempty" xml:"registryConfig,omitempty" type:"Struct"`
	// The container source type. Currently, this parameter is fixed to CONTAINER_IMAGE.
	//
	// example:
	//
	// CONTAINER_IMAGE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetAcrInstanceId() *string {
	return s.AcrInstanceId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetEntrypoint() []*string {
	return s.Entrypoint
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetImage() *string {
	return s.Image
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetImageRegistryType() *string {
	return s.ImageRegistryType
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetMcpRuntimeMode() *string {
	return s.McpRuntimeMode
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetRegistryConfig() *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig {
	return s.RegistryConfig
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) GetSourceType() *string {
	return s.SourceType
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetAcrInstanceId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.AcrInstanceId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetCommand(v []*string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.Command = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetEntrypoint(v []*string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.Entrypoint = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetImage(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.Image = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetImageRegistryType(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.ImageRegistryType = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetMcpRuntimeMode(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.McpRuntimeMode = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetRegistryConfig(v *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.RegistryConfig = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) SetSourceType(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration {
	s.SourceType = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfiguration) Validate() error {
	if s.RegistryConfig != nil {
		if err := s.RegistryConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig struct {
	// The authentication configuration for the image registry. Specify this parameter when the image registry requires username and password authentication.
	AuthConfig *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty" type:"Struct"`
	// The TLS certificate verification configuration for the image registry.
	CertConfig *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig `json:"certConfig,omitempty" xml:"certConfig,omitempty" type:"Struct"`
	// The network configuration for image pulling. Specify this parameter when the image registry is accessible only within a VPC. Function Compute pulls images through this network.
	NetworkConfig *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig `json:"networkConfig,omitempty" xml:"networkConfig,omitempty" type:"Struct"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) GetAuthConfig() *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	return s.AuthConfig
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) GetCertConfig() *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	return s.CertConfig
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) GetNetworkConfig() *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	return s.NetworkConfig
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) SetAuthConfig(v *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig {
	s.AuthConfig = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) SetCertConfig(v *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig {
	s.CertConfig = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) SetNetworkConfig(v *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig {
	s.NetworkConfig = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfig) Validate() error {
	if s.AuthConfig != nil {
		if err := s.AuthConfig.Validate(); err != nil {
			return err
		}
	}
	if s.CertConfig != nil {
		if err := s.CertConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkConfig != nil {
		if err := s.NetworkConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig struct {
	// The password for the image registry. The password is encrypted and stored on the server, and is not returned in query responses. If you omit this parameter during an update, the existing password is retained.
	//
	// example:
	//
	// example-password
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The username for the image registry.
	//
	// example:
	//
	// puller
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetPassword() *string {
	return s.Password
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetUserName() *string {
	return s.UserName
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetPassword(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.Password = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetUserName(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.UserName = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig struct {
	// Specifies whether to skip the verification of the TLS certificate for the image registry. Valid values:
	//
	// - true: The verification is skipped.
	//
	// - false: The verification is performed.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	Insecure *bool `json:"insecure,omitempty" xml:"insecure,omitempty"`
	// The Base64-encoded root CA certificate of the image registry, which is used to verify self-signed certificates.
	//
	// example:
	//
	// LS0tLS1CRUdJTi...
	RootCaCertBase64 *string `json:"rootCaCertBase64,omitempty" xml:"rootCaCertBase64,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetInsecure() *bool {
	return s.Insecure
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetRootCaCertBase64() *string {
	return s.RootCaCertBase64
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetInsecure(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.Insecure = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetRootCaCertBase64(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.RootCaCertBase64 = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigCertConfig) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig struct {
	// The ID of the security group used to pull images.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The ID of the vSwitch used to pull images.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The ID of the VPC where the image registry resides.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetSecurityGroupId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVSwitchId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VSwitchId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVpcId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VpcId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration struct {
	// Executes PRE_LIST_TOOLS, PRE_CALL_TOOL, POST_LIST_TOOLS, and POST_CALL_TOOL hooks in the order of the array.
	Hooks []*InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks `json:"hooks,omitempty" xml:"hooks,omitempty" type:"Repeated"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) GetHooks() []*InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	return s.Hooks
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) SetHooks(v []*InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration {
	s.Hooks = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfiguration) Validate() error {
	if s.Hooks != nil {
		for _, item := range s.Hooks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks struct {
	// The API version of the hook.
	//
	// example:
	//
	// 1.0
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// The description of the hook.
	//
	// example:
	//
	// Log MCP tool calling
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether to enable the hook.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The hook event.
	//
	// example:
	//
	// PRE_CALL_TOOL
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
	// The request headers of the hook.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The timeout period in milliseconds.
	//
	// example:
	//
	// 3000
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
	// The callback URL of the hook.
	//
	// example:
	//
	// https://example.com/mcp-hook
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetDescription() *string {
	return s.Description
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetEvent() *string {
	return s.Event
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetTimeout() *int32 {
	return s.Timeout
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) GetUrl() *string {
	return s.Url
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetApiVersion(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.ApiVersion = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetDescription(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Description = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetEvent(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Event = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetHeaders(v map[string]*string) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Headers = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetTimeout(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Timeout = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) SetUrl(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks {
	s.Url = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigHookConfigurationHooks) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration struct {
	// Specifies whether to collect instance metrics.
	EnableInstanceMetrics *bool `json:"enableInstanceMetrics,omitempty" xml:"enableInstanceMetrics,omitempty"`
	// Specifies whether to collect request metrics.
	EnableRequestMetrics *bool `json:"enableRequestMetrics,omitempty" xml:"enableRequestMetrics,omitempty"`
	// The start rule for Function Compute log splitting.
	//
	// example:
	//
	// DefaultRegex
	LogBeginRule *string `json:"logBeginRule,omitempty" xml:"logBeginRule,omitempty"`
	// The name of the Logstore.
	//
	// example:
	//
	// mcp-logs
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the Simple Log Service project.
	//
	// example:
	//
	// agentcore-mcp-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GetEnableInstanceMetrics() *bool {
	return s.EnableInstanceMetrics
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GetEnableRequestMetrics() *bool {
	return s.EnableRequestMetrics
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GetLogBeginRule() *string {
	return s.LogBeginRule
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GetLogstore() *string {
	return s.Logstore
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) GetProject() *string {
	return s.Project
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) SetEnableInstanceMetrics(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	s.EnableInstanceMetrics = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) SetEnableRequestMetrics(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	s.EnableRequestMetrics = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) SetLogBeginRule(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	s.LogBeginRule = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) SetLogstore(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	s.Logstore = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) SetProject(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration {
	s.Project = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigLogConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration struct {
	// For example, /mcp or /sse.
	//
	// example:
	//
	// /mcp
	EndpointPath *string `json:"endpointPath,omitempty" xml:"endpointPath,omitempty"`
	// Currently fixed at 1.
	//
	// example:
	//
	// 1
	SessionConcurrencyPerInstance *int32 `json:"sessionConcurrencyPerInstance,omitempty" xml:"sessionConcurrencyPerInstance,omitempty"`
	// Unit: seconds. Default value: 1800.
	//
	// example:
	//
	// 1800
	SessionIdleTimeoutSeconds *int32 `json:"sessionIdleTimeoutSeconds,omitempty" xml:"sessionIdleTimeoutSeconds,omitempty"`
	// Unit: seconds. Default value: 21600.
	//
	// example:
	//
	// 21600
	SessionMaxLifetimeSeconds *int32 `json:"sessionMaxLifetimeSeconds,omitempty" xml:"sessionMaxLifetimeSeconds,omitempty"`
	// Only applicable to StreamableHTTP. The default value is STATEFUL when created. If omitted during an update, the original value is retained. STATELESS disables Function Compute session affinity, and the stdio gateway does not enable stateful mode. Native HTTP services must support stateless MCP themselves.
	//
	// example:
	//
	// STATEFUL
	SessionMode *string `json:"sessionMode,omitempty" xml:"sessionMode,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GetEndpointPath() *string {
	return s.EndpointPath
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GetSessionConcurrencyPerInstance() *int32 {
	return s.SessionConcurrencyPerInstance
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GetSessionIdleTimeoutSeconds() *int32 {
	return s.SessionIdleTimeoutSeconds
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GetSessionMaxLifetimeSeconds() *int32 {
	return s.SessionMaxLifetimeSeconds
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) GetSessionMode() *string {
	return s.SessionMode
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) SetEndpointPath(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	s.EndpointPath = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) SetSessionConcurrencyPerInstance(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	s.SessionConcurrencyPerInstance = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) SetSessionIdleTimeoutSeconds(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	s.SessionIdleTimeoutSeconds = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) SetSessionMaxLifetimeSeconds(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	s.SessionMaxLifetimeSeconds = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) SetSessionMode(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration {
	s.SessionMode = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigMcpConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration struct {
	// The user group ID.
	//
	// example:
	//
	// 1000
	GroupId *int32 `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The list of NAS mount points.
	MountPoints []*InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
	// The user ID.
	//
	// example:
	//
	// 1000
	UserId *int32 `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) GetGroupId() *int32 {
	return s.GroupId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) GetMountPoints() []*InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints {
	return s.MountPoints
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) GetUserId() *int32 {
	return s.UserId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) SetGroupId(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration {
	s.GroupId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) SetMountPoints(v []*InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration {
	s.MountPoints = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) SetUserId(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration {
	s.UserId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfiguration) Validate() error {
	if s.MountPoints != nil {
		for _, item := range s.MountPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints struct {
	// Specifies whether to enable TLS.
	EnableTls *bool `json:"enableTls,omitempty" xml:"enableTls,omitempty"`
	// The local mount directory.
	//
	// example:
	//
	// /mnt/data
	MountDir *string `json:"mountDir,omitempty" xml:"mountDir,omitempty"`
	// The NAS service address.
	//
	// example:
	//
	// example.cn-hangzhou.nas.aliyuncs.com
	ServerAddr *string `json:"serverAddr,omitempty" xml:"serverAddr,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) GetEnableTls() *bool {
	return s.EnableTls
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) GetServerAddr() *string {
	return s.ServerAddr
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) SetEnableTls(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints {
	s.EnableTls = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) SetMountDir(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) SetServerAddr(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints {
	s.ServerAddr = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNasConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration struct {
	// The network mode.
	//
	// example:
	//
	// PUBLIC
	NetworkMode *string `json:"networkMode,omitempty" xml:"networkMode,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The list of vSwitch IDs.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The ID of the virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) GetNetworkMode() *string {
	return s.NetworkMode
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) GetVpcId() *string {
	return s.VpcId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) SetNetworkMode(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration {
	s.NetworkMode = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) SetSecurityGroupId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration {
	s.SecurityGroupId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) SetVSwitchIds(v []*string) *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration {
	s.VSwitchIds = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) SetVpcId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration {
	s.VpcId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigNetworkConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration struct {
	// The list of OSS mount points.
	MountPoints []*InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) GetMountPoints() []*InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	return s.MountPoints
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) SetMountPoints(v []*InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration {
	s.MountPoints = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfiguration) Validate() error {
	if s.MountPoints != nil {
		for _, item := range s.MountPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints struct {
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The path in the OSS bucket.
	//
	// example:
	//
	// /data
	BucketPath *string `json:"bucketPath,omitempty" xml:"bucketPath,omitempty"`
	// The OSS service endpoint.
	//
	// example:
	//
	// https://oss-cn-hangzhou.aliyuncs.com
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The local mount directory.
	//
	// example:
	//
	// /mnt/data
	MountDir *string `json:"mountDir,omitempty" xml:"mountDir,omitempty"`
	// Specifies whether the mount point is read-only.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GetBucketName() *string {
	return s.BucketName
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GetBucketPath() *string {
	return s.BucketPath
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GetEndpoint() *string {
	return s.Endpoint
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) SetBucketName(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketName = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) SetBucketPath(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketPath = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) SetEndpoint(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	s.Endpoint = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) SetMountDir(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) SetReadOnly(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints {
	s.ReadOnly = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigOssMountConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration struct {
	// Specifies whether to enable parameter transformation and result enhancement.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The reserved reference to the parameter transformation and result enhancement rule set.
	//
	// example:
	//
	// rules-1
	RuleSetId *string `json:"ruleSetId,omitempty" xml:"ruleSetId,omitempty"`
	// The version of the transformation rule.
	//
	// example:
	//
	// 1.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) GetRuleSetId() *string {
	return s.RuleSetId
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) GetVersion() *string {
	return s.Version
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) SetRuleSetId(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration {
	s.RuleSetId = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) SetVersion(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration {
	s.Version = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigParameterTransformConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration struct {
	// Specifies whether to enable the MCP proxy.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) SetEnabled(v bool) *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration {
	s.Enabled = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigProxyConfiguration) Validate() error {
	return dara.Validate(s)
}

type InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration struct {
	// The CPU specification, in cores. Default value: 0.25.
	//
	// example:
	//
	// 0.25
	Cpu *float64 `json:"cpu,omitempty" xml:"cpu,omitempty"`
	// The size of the temporary disk, in MB. Valid values: 512 and 10240.
	//
	// example:
	//
	// 512
	DiskSize *int32 `json:"diskSize,omitempty" xml:"diskSize,omitempty"`
	// The environment variables.
	EnvironmentVariables map[string]*string `json:"environmentVariables,omitempty" xml:"environmentVariables,omitempty"`
	// The ARN of the RAM role used when user code accesses downstream Alibaba Cloud resources.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/agentcore-mcp-execution
	ExecutionRoleArn *string `json:"executionRoleArn,omitempty" xml:"executionRoleArn,omitempty"`
	// The maximum number of concurrent requests per instance. Default value: 200.
	//
	// example:
	//
	// 200
	InstanceConcurrency *int32 `json:"instanceConcurrency,omitempty" xml:"instanceConcurrency,omitempty"`
	// The memory size, in MB. Default value: 512.
	//
	// example:
	//
	// 512
	Memory *int32 `json:"memory,omitempty" xml:"memory,omitempty"`
	// Default value: 9000.
	//
	// example:
	//
	// 9000
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The function timeout period, in seconds. Default value: 300.
	//
	// example:
	//
	// 300
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GoString() string {
	return s.String()
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetCpu() *float64 {
	return s.Cpu
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetDiskSize() *int32 {
	return s.DiskSize
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetEnvironmentVariables() map[string]*string {
	return s.EnvironmentVariables
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetExecutionRoleArn() *string {
	return s.ExecutionRoleArn
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetInstanceConcurrency() *int32 {
	return s.InstanceConcurrency
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetMemory() *int32 {
	return s.Memory
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetPort() *int32 {
	return s.Port
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) GetTimeout() *int32 {
	return s.Timeout
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetCpu(v float64) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.Cpu = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetDiskSize(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.DiskSize = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetEnvironmentVariables(v map[string]*string) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.EnvironmentVariables = v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetExecutionRoleArn(v string) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.ExecutionRoleArn = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetInstanceConcurrency(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.InstanceConcurrency = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetMemory(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.Memory = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetPort(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.Port = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) SetTimeout(v int32) *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration {
	s.Timeout = &v
	return s
}

func (s *InstallMcpMarketItemRequestBodyDeploymentConfigRuntimeConfiguration) Validate() error {
	return dara.Validate(s)
}
