// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHttpApiRouteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackendConfig(v *UpdateHttpApiRouteRequestBackendConfig) *UpdateHttpApiRouteRequest
	GetBackendConfig() *UpdateHttpApiRouteRequestBackendConfig
	SetDescription(v string) *UpdateHttpApiRouteRequest
	GetDescription() *string
	SetDfpConfig(v *UpdateHttpApiRouteRequestDfpConfig) *UpdateHttpApiRouteRequest
	GetDfpConfig() *UpdateHttpApiRouteRequestDfpConfig
	SetDomainIds(v []*string) *UpdateHttpApiRouteRequest
	GetDomainIds() []*string
	SetEnvironmentId(v string) *UpdateHttpApiRouteRequest
	GetEnvironmentId() *string
	SetExpectedPolicyRevision(v string) *UpdateHttpApiRouteRequest
	GetExpectedPolicyRevision() *string
	SetGatewayId(v string) *UpdateHttpApiRouteRequest
	GetGatewayId() *string
	SetMatch(v *HttpRouteMatch) *UpdateHttpApiRouteRequest
	GetMatch() *HttpRouteMatch
	SetMcpRouteConfig(v *UpdateHttpApiRouteRequestMcpRouteConfig) *UpdateHttpApiRouteRequest
	GetMcpRouteConfig() *UpdateHttpApiRouteRequestMcpRouteConfig
	SetPolicyConfigs(v []*HttpApiPolicyConfigs) *UpdateHttpApiRouteRequest
	GetPolicyConfigs() []*HttpApiPolicyConfigs
}

type UpdateHttpApiRouteRequest struct {
	// The backend service configurations of the route.
	BackendConfig *UpdateHttpApiRouteRequestBackendConfig `json:"backendConfig,omitempty" xml:"backendConfig,omitempty" type:"Struct"`
	// The description of the route.
	//
	// example:
	//
	// Product center service route
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The current ExtProc service selection for fixed DFP routes. Only mounted routes can be edited. This parameter cannot be submitted together with backendConfig, mcpRouteConfig, or policyConfigs.
	DfpConfig *UpdateHttpApiRouteRequestDfpConfig `json:"dfpConfig,omitempty" xml:"dfpConfig,omitempty" type:"Struct"`
	// The list of domain name IDs bound to the route.
	DomainIds []*string `json:"domainIds,omitempty" xml:"domainIds,omitempty" type:"Repeated"`
	// Deprecated
	//
	// The deprecated ID of the release environment. Use gatewayId to verify or maintain route ownership. This parameter is retained for compatibility with legacy calls. If only the environment ID is specified and it belongs to another gateway, the historical explicit rebinding semantics are still applied.
	//
	// example:
	//
	// env-cquqsollhtgid***
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The conditional update version of the route policy. This parameter is optional. If it is not specified, compatibility with legacy calls is maintained. If you specify the policyRevision returned by GetHttpApiRoute and the policy has changed, Conflict.RoutePolicyChanged is returned.
	//
	// example:
	//
	// 4f53cda18c2baa0c0354bb5f9a3ecbe5ed12ab4d8e11ba873c2f11161202b945
	ExpectedPolicyRevision *string `json:"expectedPolicyRevision,omitempty" xml:"expectedPolicyRevision,omitempty"`
	// The ID of the gateway. This parameter replaces the deprecated environment ID to verify the gateway to which the route belongs. If the gateway ID does not match the gateway to which the route record belongs, the request is rejected. If the environment ID is omitted, the route ownership remains unchanged.
	//
	// example:
	//
	// gw-xxx
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The match rules of the route.
	Match *HttpRouteMatch `json:"match,omitempty" xml:"match,omitempty"`
	// The MCP route configuration.
	McpRouteConfig *UpdateHttpApiRouteRequestMcpRouteConfig `json:"mcpRouteConfig,omitempty" xml:"mcpRouteConfig,omitempty" type:"Struct"`
	// The route-level policy configurations.
	PolicyConfigs []*HttpApiPolicyConfigs `json:"policyConfigs,omitempty" xml:"policyConfigs,omitempty" type:"Repeated"`
}

func (s UpdateHttpApiRouteRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRouteRequest) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRouteRequest) GetBackendConfig() *UpdateHttpApiRouteRequestBackendConfig {
	return s.BackendConfig
}

func (s *UpdateHttpApiRouteRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateHttpApiRouteRequest) GetDfpConfig() *UpdateHttpApiRouteRequestDfpConfig {
	return s.DfpConfig
}

func (s *UpdateHttpApiRouteRequest) GetDomainIds() []*string {
	return s.DomainIds
}

func (s *UpdateHttpApiRouteRequest) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *UpdateHttpApiRouteRequest) GetExpectedPolicyRevision() *string {
	return s.ExpectedPolicyRevision
}

func (s *UpdateHttpApiRouteRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateHttpApiRouteRequest) GetMatch() *HttpRouteMatch {
	return s.Match
}

func (s *UpdateHttpApiRouteRequest) GetMcpRouteConfig() *UpdateHttpApiRouteRequestMcpRouteConfig {
	return s.McpRouteConfig
}

func (s *UpdateHttpApiRouteRequest) GetPolicyConfigs() []*HttpApiPolicyConfigs {
	return s.PolicyConfigs
}

func (s *UpdateHttpApiRouteRequest) SetBackendConfig(v *UpdateHttpApiRouteRequestBackendConfig) *UpdateHttpApiRouteRequest {
	s.BackendConfig = v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetDescription(v string) *UpdateHttpApiRouteRequest {
	s.Description = &v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetDfpConfig(v *UpdateHttpApiRouteRequestDfpConfig) *UpdateHttpApiRouteRequest {
	s.DfpConfig = v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetDomainIds(v []*string) *UpdateHttpApiRouteRequest {
	s.DomainIds = v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetEnvironmentId(v string) *UpdateHttpApiRouteRequest {
	s.EnvironmentId = &v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetExpectedPolicyRevision(v string) *UpdateHttpApiRouteRequest {
	s.ExpectedPolicyRevision = &v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetGatewayId(v string) *UpdateHttpApiRouteRequest {
	s.GatewayId = &v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetMatch(v *HttpRouteMatch) *UpdateHttpApiRouteRequest {
	s.Match = v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetMcpRouteConfig(v *UpdateHttpApiRouteRequestMcpRouteConfig) *UpdateHttpApiRouteRequest {
	s.McpRouteConfig = v
	return s
}

func (s *UpdateHttpApiRouteRequest) SetPolicyConfigs(v []*HttpApiPolicyConfigs) *UpdateHttpApiRouteRequest {
	s.PolicyConfigs = v
	return s
}

func (s *UpdateHttpApiRouteRequest) Validate() error {
	if s.BackendConfig != nil {
		if err := s.BackendConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DfpConfig != nil {
		if err := s.DfpConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Match != nil {
		if err := s.Match.Validate(); err != nil {
			return err
		}
	}
	if s.McpRouteConfig != nil {
		if err := s.McpRouteConfig.Validate(); err != nil {
			return err
		}
	}
	if s.PolicyConfigs != nil {
		for _, item := range s.PolicyConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateHttpApiRouteRequestBackendConfig struct {
	// The backend service scenario, such as SingleService.
	//
	// example:
	//
	// SingleService
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The list of backend services for the route.
	Services []*UpdateHttpApiRouteRequestBackendConfigServices `json:"services,omitempty" xml:"services,omitempty" type:"Repeated"`
}

func (s UpdateHttpApiRouteRequestBackendConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRouteRequestBackendConfig) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRouteRequestBackendConfig) GetScene() *string {
	return s.Scene
}

func (s *UpdateHttpApiRouteRequestBackendConfig) GetServices() []*UpdateHttpApiRouteRequestBackendConfigServices {
	return s.Services
}

func (s *UpdateHttpApiRouteRequestBackendConfig) SetScene(v string) *UpdateHttpApiRouteRequestBackendConfig {
	s.Scene = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfig) SetServices(v []*UpdateHttpApiRouteRequestBackendConfigServices) *UpdateHttpApiRouteRequestBackendConfig {
	s.Services = v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfig) Validate() error {
	if s.Services != nil {
		for _, item := range s.Services {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateHttpApiRouteRequestBackendConfigServices struct {
	// The group of the service. This is used for HTTP-to-Dubbo conversion scenarios.
	//
	// example:
	//
	// DEFAULT_GROUP
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// The HTTP-to-Dubbo protocol conversion configuration. This is only supported for SingleService MSE_NACOS DUBBO backends of HTTP APIs.
	//
	// example:
	//
	// {"dubboServiceName":"com.alibaba.nacos.example.dubbo.service.DemoService","dubboServiceVersion":"1.0.0","dubboServiceGroup":"DEV","methodMapList":[{"dubboMethodName":"sayName","httpMethod":"ALL_GET","methodPath":"/dubbo/sayName","passThroughAllHeaders":"PASS_ALL"}]}
	HttpDubboTranscoder *HttpDubboTranscoder `json:"httpDubboTranscoder,omitempty" xml:"httpDubboTranscoder,omitempty"`
	// The name of the target model. This field is shared by multiple existing model backend scenarios. The specific routing or model rewriting semantics are determined by backendConfig.scene. This field is required for the SemanticRouter scenario. If this field is not specified for the AiAutoRouter scenario, the default model of the AI service is used.
	//
	// example:
	//
	// qwen-plus
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The namespace of the service. This is used for HTTP-to-Dubbo conversion scenarios.
	//
	// example:
	//
	// public
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The service port. Do not specify this parameter for dynamic ports.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The service protocol:
	//
	// - HTTP.
	//
	// - HTTPS.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The ID of the backend service.
	//
	// example:
	//
	// svc-cr6pk4tlhtgm58e***
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The source type of the service. MSE_NACOS is used for HTTP-to-Dubbo conversion scenarios.
	//
	// example:
	//
	// MSE_NACOS
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The version of the backend service, such as v1.
	//
	// example:
	//
	// v1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The percentage value of the traffic ratio.
	//
	// example:
	//
	// 49
	Weight *int32 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s UpdateHttpApiRouteRequestBackendConfigServices) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRouteRequestBackendConfigServices) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetGroupName() *string {
	return s.GroupName
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetHttpDubboTranscoder() *HttpDubboTranscoder {
	return s.HttpDubboTranscoder
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetModelName() *string {
	return s.ModelName
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetNamespace() *string {
	return s.Namespace
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetPort() *int32 {
	return s.Port
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetServiceId() *string {
	return s.ServiceId
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetVersion() *string {
	return s.Version
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) GetWeight() *int32 {
	return s.Weight
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetGroupName(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.GroupName = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetHttpDubboTranscoder(v *HttpDubboTranscoder) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.HttpDubboTranscoder = v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetModelName(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.ModelName = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetNamespace(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.Namespace = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetPort(v int32) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.Port = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetProtocol(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.Protocol = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetServiceId(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.ServiceId = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetSourceType(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.SourceType = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetVersion(v string) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.Version = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) SetWeight(v int32) *UpdateHttpApiRouteRequestBackendConfigServices {
	s.Weight = &v
	return s
}

func (s *UpdateHttpApiRouteRequestBackendConfigServices) Validate() error {
	if s.HttpDubboTranscoder != nil {
		if err := s.HttpDubboTranscoder.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateHttpApiRouteRequestDfpConfig struct {
	// The ID of the ExtProc service mounted to the current route. When you update a fixed DFP route, this value must be consistent with the existing service. Service switching is not supported.
	//
	// example:
	//
	// svc-cr8k0udlhtgt80sh7png
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s UpdateHttpApiRouteRequestDfpConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRouteRequestDfpConfig) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRouteRequestDfpConfig) GetServiceId() *string {
	return s.ServiceId
}

func (s *UpdateHttpApiRouteRequestDfpConfig) SetServiceId(v string) *UpdateHttpApiRouteRequestDfpConfig {
	s.ServiceId = &v
	return s
}

func (s *UpdateHttpApiRouteRequestDfpConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateHttpApiRouteRequestMcpRouteConfig struct {
	// The exposed URI path.
	//
	// example:
	//
	// /mcp/chat
	ExposedUriPath *string `json:"exposedUriPath,omitempty" xml:"exposedUriPath,omitempty"`
	// Specifies whether to enable MCP statistics.
	//
	// example:
	//
	// true
	McpStatisticsEnable *bool `json:"mcpStatisticsEnable,omitempty" xml:"mcpStatisticsEnable,omitempty"`
	// The MCP routing protocol, such as SSE.
	//
	// example:
	//
	// SSE
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s UpdateHttpApiRouteRequestMcpRouteConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateHttpApiRouteRequestMcpRouteConfig) GoString() string {
	return s.String()
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) GetExposedUriPath() *string {
	return s.ExposedUriPath
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) GetMcpStatisticsEnable() *bool {
	return s.McpStatisticsEnable
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) SetExposedUriPath(v string) *UpdateHttpApiRouteRequestMcpRouteConfig {
	s.ExposedUriPath = &v
	return s
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) SetMcpStatisticsEnable(v bool) *UpdateHttpApiRouteRequestMcpRouteConfig {
	s.McpStatisticsEnable = &v
	return s
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) SetProtocol(v string) *UpdateHttpApiRouteRequestMcpRouteConfig {
	s.Protocol = &v
	return s
}

func (s *UpdateHttpApiRouteRequestMcpRouteConfig) Validate() error {
	return dara.Validate(s)
}
