// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHttpApiRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentProtocols(v []*string) *UpdateHttpApiRequest
	GetAgentProtocols() []*string
	SetAiProtocols(v []*string) *UpdateHttpApiRequest
	GetAiProtocols() []*string
	SetAuthConfig(v *AuthConfig) *UpdateHttpApiRequest
	GetAuthConfig() *AuthConfig
	SetBasePath(v string) *UpdateHttpApiRequest
	GetBasePath() *string
	SetDeployConfigs(v []*HttpApiDeployConfig) *UpdateHttpApiRequest
	GetDeployConfigs() []*HttpApiDeployConfig
	SetDescription(v string) *UpdateHttpApiRequest
	GetDescription() *string
	SetEnableAuth(v bool) *UpdateHttpApiRequest
	GetEnableAuth() *bool
	SetFirstByteTimeout(v int32) *UpdateHttpApiRequest
	GetFirstByteTimeout() *int32
	SetIngressConfig(v *UpdateHttpApiRequestIngressConfig) *UpdateHttpApiRequest
	GetIngressConfig() *UpdateHttpApiRequestIngressConfig
	SetOnlyChangeConfig(v bool) *UpdateHttpApiRequest
	GetOnlyChangeConfig() *bool
	SetProtocols(v []*string) *UpdateHttpApiRequest
	GetProtocols() []*string
	SetRemoveBasePathOnForward(v bool) *UpdateHttpApiRequest
	GetRemoveBasePathOnForward() *bool
	SetVersionConfig(v *HttpApiVersionConfig) *UpdateHttpApiRequest
	GetVersionConfig() *HttpApiVersionConfig
	SetClientToken(v string) *UpdateHttpApiRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateHttpApiRequest
	GetDryRun() *bool
}

type UpdateHttpApiRequest struct {
	// The list of agent protocols.
	AgentProtocols []*string `json:"agentProtocols,omitempty" xml:"agentProtocols,omitempty" type:"Repeated"`
	// The list of AI protocols.
	AiProtocols []*string `json:"aiProtocols,omitempty" xml:"aiProtocols,omitempty" type:"Repeated"`
	// The permission authentication configuration.
	AuthConfig *AuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty"`
	// The base path of the API, which must start with a forward slash (/).
	//
	// example:
	//
	// /v1
	BasePath *string `json:"basePath,omitempty" xml:"basePath,omitempty"`
	// The list of API deployment configurations.
	DeployConfigs []*HttpApiDeployConfig `json:"deployConfigs,omitempty" xml:"deployConfigs,omitempty" type:"Repeated"`
	// The description of the API.
	//
	// example:
	//
	// Update API description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether to enable permission authentication.
	//
	// example:
	//
	// true
	EnableAuth *bool `json:"enableAuth,omitempty" xml:"enableAuth,omitempty"`
	// The time-to-first-byte timeout, in seconds.
	//
	// example:
	//
	// 30
	FirstByteTimeout *int32 `json:"firstByteTimeout,omitempty" xml:"firstByteTimeout,omitempty"`
	// The configuration information of the HTTP Ingress API.
	IngressConfig *UpdateHttpApiRequestIngressConfig `json:"ingressConfig,omitempty" xml:"ingressConfig,omitempty" type:"Struct"`
	// Specifies whether to only modify the configuration. A value of true indicates that only the configuration is modified without triggering a redeployment.
	//
	// example:
	//
	// true
	OnlyChangeConfig *bool `json:"onlyChangeConfig,omitempty" xml:"onlyChangeConfig,omitempty"`
	// The list of API access protocols.
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// Specifies whether to remove the base path during forwarding.
	//
	// example:
	//
	// true
	RemoveBasePathOnForward *bool `json:"removeBasePathOnForward,omitempty" xml:"removeBasePathOnForward,omitempty"`
	// The API versioning configuration.
	VersionConfig *HttpApiVersionConfig `json:"versionConfig,omitempty" xml:"versionConfig,omitempty"`
	// The idempotent request token. If you call the same HTTP API with the same clientToken and request parameters, the system returns the result of the first successful call.
	//
	// example:
	//
	// update-http-api-client-token-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Specifies whether to perform a dry run. If you set this parameter to true, the system performs all synchronous checks consistent with a real update but does not update any configurations or produce side effects. If this parameter is left empty or set to false, the behavior is consistent with the existing version.
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
}

func (s UpdateHttpApiRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRequest) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRequest) GetAgentProtocols() []*string {
	return s.AgentProtocols
}

func (s *UpdateHttpApiRequest) GetAiProtocols() []*string {
	return s.AiProtocols
}

func (s *UpdateHttpApiRequest) GetAuthConfig() *AuthConfig {
	return s.AuthConfig
}

func (s *UpdateHttpApiRequest) GetBasePath() *string {
	return s.BasePath
}

func (s *UpdateHttpApiRequest) GetDeployConfigs() []*HttpApiDeployConfig {
	return s.DeployConfigs
}

func (s *UpdateHttpApiRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateHttpApiRequest) GetEnableAuth() *bool {
	return s.EnableAuth
}

func (s *UpdateHttpApiRequest) GetFirstByteTimeout() *int32 {
	return s.FirstByteTimeout
}

func (s *UpdateHttpApiRequest) GetIngressConfig() *UpdateHttpApiRequestIngressConfig {
	return s.IngressConfig
}

func (s *UpdateHttpApiRequest) GetOnlyChangeConfig() *bool {
	return s.OnlyChangeConfig
}

func (s *UpdateHttpApiRequest) GetProtocols() []*string {
	return s.Protocols
}

func (s *UpdateHttpApiRequest) GetRemoveBasePathOnForward() *bool {
	return s.RemoveBasePathOnForward
}

func (s *UpdateHttpApiRequest) GetVersionConfig() *HttpApiVersionConfig {
	return s.VersionConfig
}

func (s *UpdateHttpApiRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateHttpApiRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateHttpApiRequest) SetAgentProtocols(v []*string) *UpdateHttpApiRequest {
	s.AgentProtocols = v
	return s
}

func (s *UpdateHttpApiRequest) SetAiProtocols(v []*string) *UpdateHttpApiRequest {
	s.AiProtocols = v
	return s
}

func (s *UpdateHttpApiRequest) SetAuthConfig(v *AuthConfig) *UpdateHttpApiRequest {
	s.AuthConfig = v
	return s
}

func (s *UpdateHttpApiRequest) SetBasePath(v string) *UpdateHttpApiRequest {
	s.BasePath = &v
	return s
}

func (s *UpdateHttpApiRequest) SetDeployConfigs(v []*HttpApiDeployConfig) *UpdateHttpApiRequest {
	s.DeployConfigs = v
	return s
}

func (s *UpdateHttpApiRequest) SetDescription(v string) *UpdateHttpApiRequest {
	s.Description = &v
	return s
}

func (s *UpdateHttpApiRequest) SetEnableAuth(v bool) *UpdateHttpApiRequest {
	s.EnableAuth = &v
	return s
}

func (s *UpdateHttpApiRequest) SetFirstByteTimeout(v int32) *UpdateHttpApiRequest {
	s.FirstByteTimeout = &v
	return s
}

func (s *UpdateHttpApiRequest) SetIngressConfig(v *UpdateHttpApiRequestIngressConfig) *UpdateHttpApiRequest {
	s.IngressConfig = v
	return s
}

func (s *UpdateHttpApiRequest) SetOnlyChangeConfig(v bool) *UpdateHttpApiRequest {
	s.OnlyChangeConfig = &v
	return s
}

func (s *UpdateHttpApiRequest) SetProtocols(v []*string) *UpdateHttpApiRequest {
	s.Protocols = v
	return s
}

func (s *UpdateHttpApiRequest) SetRemoveBasePathOnForward(v bool) *UpdateHttpApiRequest {
	s.RemoveBasePathOnForward = &v
	return s
}

func (s *UpdateHttpApiRequest) SetVersionConfig(v *HttpApiVersionConfig) *UpdateHttpApiRequest {
	s.VersionConfig = v
	return s
}

func (s *UpdateHttpApiRequest) SetClientToken(v string) *UpdateHttpApiRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateHttpApiRequest) SetDryRun(v bool) *UpdateHttpApiRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateHttpApiRequest) Validate() error {
	if s.AuthConfig != nil {
		if err := s.AuthConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DeployConfigs != nil {
		for _, item := range s.DeployConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.IngressConfig != nil {
		if err := s.IngressConfig.Validate(); err != nil {
			return err
		}
	}
	if s.VersionConfig != nil {
		if err := s.VersionConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateHttpApiRequestIngressConfig struct {
	// Deprecated
	//
	// The environment ID.
	//
	// example:
	//
	// env-cr6ql0tlhtgmc****
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The gateway instance ID. You must provide at least one of this parameter and environmentId. If you provide only this parameter, the server parses the unique default environment of the gateway.
	//
	// example:
	//
	// gw-xx
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The Ingress class to listen on.
	//
	// example:
	//
	// mse
	IngressClass *string `json:"ingressClass,omitempty" xml:"ingressClass,omitempty"`
	// Specifies whether to update the IP address in the Ingress status.
	//
	// example:
	//
	// false
	OverrideIngressIp *bool `json:"overrideIngressIp,omitempty" xml:"overrideIngressIp,omitempty"`
	// The source ID.
	//
	// example:
	//
	// src-crdddallhtgtr****
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The namespace to watch.
	//
	// example:
	//
	// default
	WatchNamespace *string `json:"watchNamespace,omitempty" xml:"watchNamespace,omitempty"`
}

func (s UpdateHttpApiRequestIngressConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRequestIngressConfig) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRequestIngressConfig) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *UpdateHttpApiRequestIngressConfig) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateHttpApiRequestIngressConfig) GetIngressClass() *string {
	return s.IngressClass
}

func (s *UpdateHttpApiRequestIngressConfig) GetOverrideIngressIp() *bool {
	return s.OverrideIngressIp
}

func (s *UpdateHttpApiRequestIngressConfig) GetSourceId() *string {
	return s.SourceId
}

func (s *UpdateHttpApiRequestIngressConfig) GetWatchNamespace() *string {
	return s.WatchNamespace
}

func (s *UpdateHttpApiRequestIngressConfig) SetEnvironmentId(v string) *UpdateHttpApiRequestIngressConfig {
	s.EnvironmentId = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) SetGatewayId(v string) *UpdateHttpApiRequestIngressConfig {
	s.GatewayId = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) SetIngressClass(v string) *UpdateHttpApiRequestIngressConfig {
	s.IngressClass = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) SetOverrideIngressIp(v bool) *UpdateHttpApiRequestIngressConfig {
	s.OverrideIngressIp = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) SetSourceId(v string) *UpdateHttpApiRequestIngressConfig {
	s.SourceId = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) SetWatchNamespace(v string) *UpdateHttpApiRequestIngressConfig {
	s.WatchNamespace = &v
	return s
}

func (s *UpdateHttpApiRequestIngressConfig) Validate() error {
	return dara.Validate(s)
}
