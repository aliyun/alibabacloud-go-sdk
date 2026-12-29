// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpApiDeployConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAiAutoRouterSubtype(v string) *HttpApiDeployConfig
	GetAiAutoRouterSubtype() *string
	SetAutoDeploy(v bool) *HttpApiDeployConfig
	GetAutoDeploy() *bool
	SetBackendScene(v string) *HttpApiDeployConfig
	GetBackendScene() *string
	SetBuiltinRouteNames(v []*string) *HttpApiDeployConfig
	GetBuiltinRouteNames() []*string
	SetCustomDomainIds(v []*string) *HttpApiDeployConfig
	GetCustomDomainIds() []*string
	SetCustomDomainInfos(v []*HttpApiDeployConfigCustomDomainInfos) *HttpApiDeployConfig
	GetCustomDomainInfos() []*HttpApiDeployConfigCustomDomainInfos
	SetDfpConfig(v *HttpApiDeployConfigDfpConfig) *HttpApiDeployConfig
	GetDfpConfig() *HttpApiDeployConfigDfpConfig
	SetEnableSystemModels(v bool) *HttpApiDeployConfig
	GetEnableSystemModels() *bool
	SetEnvDomainIds(v []*string) *HttpApiDeployConfig
	GetEnvDomainIds() []*string
	SetEnvDomainInfos(v []*HttpApiDeployConfigEnvDomainInfos) *HttpApiDeployConfig
	GetEnvDomainInfos() []*HttpApiDeployConfigEnvDomainInfos
	SetEnvironmentId(v string) *HttpApiDeployConfig
	GetEnvironmentId() *string
	SetGatewayId(v string) *HttpApiDeployConfig
	GetGatewayId() *string
	SetGatewayInfo(v *GatewayInfo) *HttpApiDeployConfig
	GetGatewayInfo() *GatewayInfo
	SetGatewayType(v string) *HttpApiDeployConfig
	GetGatewayType() *string
	SetMock(v *HttpApiMockContract) *HttpApiDeployConfig
	GetMock() *HttpApiMockContract
	SetPolicyConfigs(v []*HttpApiPolicyConfigs) *HttpApiDeployConfig
	GetPolicyConfigs() []*HttpApiPolicyConfigs
	SetRestApiRouteMode(v string) *HttpApiDeployConfig
	GetRestApiRouteMode() *string
	SetRouteBackend(v *Backend) *HttpApiDeployConfig
	GetRouteBackend() *Backend
	SetServiceConfigs(v []*HttpApiDeployConfigServiceConfigs) *HttpApiDeployConfig
	GetServiceConfigs() []*HttpApiDeployConfigServiceConfigs
	SetSubDomains(v []*HttpApiDeployConfigSubDomains) *HttpApiDeployConfig
	GetSubDomains() []*HttpApiDeployConfigSubDomains
	SetSystemModelTiers(v []*string) *HttpApiDeployConfig
	GetSystemModelTiers() []*string
	SetTaskDifficultyRouting(v *TaskDifficultyRouting) *HttpApiDeployConfig
	GetTaskDifficultyRouting() *TaskDifficultyRouting
	SetTaskScenarioRouting(v *TaskScenarioRouting) *HttpApiDeployConfig
	GetTaskScenarioRouting() *TaskScenarioRouting
}

type HttpApiDeployConfig struct {
	// The intelligent routing subtype. TaskDifficulty routes by task difficulty, and TaskScenario routes by task scenario. If this field is omitted during creation, task difficulty is used. If omitted during an update to an existing API, the saved value is retained.
	//
	// example:
	//
	// TaskScenario
	AiAutoRouterSubtype *string `json:"aiAutoRouterSubtype,omitempty" xml:"aiAutoRouterSubtype,omitempty"`
	// Specifies whether to deploy automatically.
	//
	// example:
	//
	// true
	AutoDeploy *bool `json:"autoDeploy,omitempty" xml:"autoDeploy,omitempty"`
	// The publish scenario.
	//
	// example:
	//
	// SingleService
	BackendScene *string `json:"backendScene,omitempty" xml:"backendScene,omitempty"`
	// The list of built-in route names.
	BuiltinRouteNames []*string `json:"builtinRouteNames,omitempty" xml:"builtinRouteNames,omitempty" type:"Repeated"`
	// The list of custom domain IDs.
	CustomDomainIds []*string `json:"customDomainIds,omitempty" xml:"customDomainIds,omitempty" type:"Repeated"`
	// The list of custom domain content.
	CustomDomainInfos []*HttpApiDeployConfigCustomDomainInfos `json:"customDomainInfos,omitempty" xml:"customDomainInfos,omitempty" type:"Repeated"`
	// The combination of fixed dynamic forwarding and ExtProc. For REST APIs, this is submitted in the deployConfigs of the operation. For ModelAPIs, this is submitted in the deployConfigs of the API. When creating either, both gatewayId and dfpConfig.serviceId must be submitted in the same configuration item. The server verifies that the gateway and service belong to the same entity and determines the default environment and backend. GetHttpApiOperation, ListHttpApiOperations, GetHttpApi, and ListHttpApis return the entire object only when the corresponding resource is precisely mounted with the plugin bound to the current gateway. API-level configurations for standard HTTP APIs do not support this field.
	DfpConfig *HttpApiDeployConfigDfpConfig `json:"dfpConfig,omitempty" xml:"dfpConfig,omitempty" type:"Struct"`
	// Specifies whether to enable gateway system models. This takes effect only when the publish scenario is AiAutoRouter. Default value: false. This field is used for backward compatibility with older clients. If systemModelTiers is not submitted, true indicates that all three tiers of system models are enabled, and false indicates that none are enabled.
	//
	// example:
	//
	// true
	EnableSystemModels *bool `json:"enableSystemModels,omitempty" xml:"enableSystemModels,omitempty"`
	// The list of environment domain IDs. If not provided, all environment domains are bound. An empty array indicates that no environment domains are bound.
	EnvDomainIds []*string `json:"envDomainIds,omitempty" xml:"envDomainIds,omitempty" type:"Repeated"`
	// The list of environment domain names.
	EnvDomainInfos []*HttpApiDeployConfigEnvDomainInfos `json:"envDomainInfos,omitempty" xml:"envDomainInfos,omitempty" type:"Repeated"`
	// Deprecated
	//
	// The environment ID.
	//
	// example:
	//
	// env-xxx
	EnvironmentId *string `json:"environmentId,omitempty" xml:"environmentId,omitempty"`
	// The gateway instance ID.
	//
	// example:
	//
	// gw-xx
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The gateway information.
	//
	// if can be null:
	// true
	GatewayInfo *GatewayInfo `json:"gatewayInfo,omitempty" xml:"gatewayInfo,omitempty"`
	// The gateway type.
	//
	// example:
	//
	// API
	GatewayType *string `json:"gatewayType,omitempty" xml:"gatewayType,omitempty"`
	// The mock configuration.
	//
	// if can be null:
	// true
	Mock *HttpApiMockContract `json:"mock,omitempty" xml:"mock,omitempty"`
	// The list of policy configurations.
	PolicyConfigs []*HttpApiPolicyConfigs `json:"policyConfigs,omitempty" xml:"policyConfigs,omitempty" type:"Repeated"`
	// The current online routing mode for REST APIs. ordinary indicates operation-by-operation routing, and compressed indicates single-prefix routing for the API. This field is not returned for non-REST APIs.
	//
	// example:
	//
	// ordinary
	RestApiRouteMode *string `json:"restApiRouteMode,omitempty" xml:"restApiRouteMode,omitempty"`
	// The backend service information.
	//
	// if can be null:
	// true
	RouteBackend *Backend `json:"routeBackend,omitempty" xml:"routeBackend,omitempty"`
	// The list of service configurations.
	ServiceConfigs []*HttpApiDeployConfigServiceConfigs `json:"serviceConfigs,omitempty" xml:"serviceConfigs,omitempty" type:"Repeated"`
	// The list of subdomains.
	SubDomains []*HttpApiDeployConfigSubDomains `json:"subDomains,omitempty" xml:"subDomains,omitempty" type:"Repeated"`
	// The collection of explicitly enabled gateway system model capability tiers. This takes effect only when the publish scenario is AiAutoRouter. Valid values: economy, standard, and premium. An explicitly empty array indicates that no system models are enabled.
	//
	// example:
	//
	// ["economy","standard","premium"]
	SystemModelTiers []*string `json:"systemModelTiers,omitempty" xml:"systemModelTiers,omitempty" type:"Repeated"`
	// The three-tier target configuration by task difficulty. This applies only to dedicated instances that support this capability and have only Chat enabled. If the entire item is omitted during an update, the original configuration is retained.
	TaskDifficultyRouting *TaskDifficultyRouting `json:"taskDifficultyRouting,omitempty" xml:"taskDifficultyRouting,omitempty"`
	// The routing configuration by task scenario. This includes up to 10 customer categories and one required fallback model.
	TaskScenarioRouting *TaskScenarioRouting `json:"taskScenarioRouting,omitempty" xml:"taskScenarioRouting,omitempty"`
}

func (s HttpApiDeployConfig) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfig) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfig) GetAiAutoRouterSubtype() *string {
	return s.AiAutoRouterSubtype
}

func (s *HttpApiDeployConfig) GetAutoDeploy() *bool {
	return s.AutoDeploy
}

func (s *HttpApiDeployConfig) GetBackendScene() *string {
	return s.BackendScene
}

func (s *HttpApiDeployConfig) GetBuiltinRouteNames() []*string {
	return s.BuiltinRouteNames
}

func (s *HttpApiDeployConfig) GetCustomDomainIds() []*string {
	return s.CustomDomainIds
}

func (s *HttpApiDeployConfig) GetCustomDomainInfos() []*HttpApiDeployConfigCustomDomainInfos {
	return s.CustomDomainInfos
}

func (s *HttpApiDeployConfig) GetDfpConfig() *HttpApiDeployConfigDfpConfig {
	return s.DfpConfig
}

func (s *HttpApiDeployConfig) GetEnableSystemModels() *bool {
	return s.EnableSystemModels
}

func (s *HttpApiDeployConfig) GetEnvDomainIds() []*string {
	return s.EnvDomainIds
}

func (s *HttpApiDeployConfig) GetEnvDomainInfos() []*HttpApiDeployConfigEnvDomainInfos {
	return s.EnvDomainInfos
}

func (s *HttpApiDeployConfig) GetEnvironmentId() *string {
	return s.EnvironmentId
}

func (s *HttpApiDeployConfig) GetGatewayId() *string {
	return s.GatewayId
}

func (s *HttpApiDeployConfig) GetGatewayInfo() *GatewayInfo {
	return s.GatewayInfo
}

func (s *HttpApiDeployConfig) GetGatewayType() *string {
	return s.GatewayType
}

func (s *HttpApiDeployConfig) GetMock() *HttpApiMockContract {
	return s.Mock
}

func (s *HttpApiDeployConfig) GetPolicyConfigs() []*HttpApiPolicyConfigs {
	return s.PolicyConfigs
}

func (s *HttpApiDeployConfig) GetRestApiRouteMode() *string {
	return s.RestApiRouteMode
}

func (s *HttpApiDeployConfig) GetRouteBackend() *Backend {
	return s.RouteBackend
}

func (s *HttpApiDeployConfig) GetServiceConfigs() []*HttpApiDeployConfigServiceConfigs {
	return s.ServiceConfigs
}

func (s *HttpApiDeployConfig) GetSubDomains() []*HttpApiDeployConfigSubDomains {
	return s.SubDomains
}

func (s *HttpApiDeployConfig) GetSystemModelTiers() []*string {
	return s.SystemModelTiers
}

func (s *HttpApiDeployConfig) GetTaskDifficultyRouting() *TaskDifficultyRouting {
	return s.TaskDifficultyRouting
}

func (s *HttpApiDeployConfig) GetTaskScenarioRouting() *TaskScenarioRouting {
	return s.TaskScenarioRouting
}

func (s *HttpApiDeployConfig) SetAiAutoRouterSubtype(v string) *HttpApiDeployConfig {
	s.AiAutoRouterSubtype = &v
	return s
}

func (s *HttpApiDeployConfig) SetAutoDeploy(v bool) *HttpApiDeployConfig {
	s.AutoDeploy = &v
	return s
}

func (s *HttpApiDeployConfig) SetBackendScene(v string) *HttpApiDeployConfig {
	s.BackendScene = &v
	return s
}

func (s *HttpApiDeployConfig) SetBuiltinRouteNames(v []*string) *HttpApiDeployConfig {
	s.BuiltinRouteNames = v
	return s
}

func (s *HttpApiDeployConfig) SetCustomDomainIds(v []*string) *HttpApiDeployConfig {
	s.CustomDomainIds = v
	return s
}

func (s *HttpApiDeployConfig) SetCustomDomainInfos(v []*HttpApiDeployConfigCustomDomainInfos) *HttpApiDeployConfig {
	s.CustomDomainInfos = v
	return s
}

func (s *HttpApiDeployConfig) SetDfpConfig(v *HttpApiDeployConfigDfpConfig) *HttpApiDeployConfig {
	s.DfpConfig = v
	return s
}

func (s *HttpApiDeployConfig) SetEnableSystemModels(v bool) *HttpApiDeployConfig {
	s.EnableSystemModels = &v
	return s
}

func (s *HttpApiDeployConfig) SetEnvDomainIds(v []*string) *HttpApiDeployConfig {
	s.EnvDomainIds = v
	return s
}

func (s *HttpApiDeployConfig) SetEnvDomainInfos(v []*HttpApiDeployConfigEnvDomainInfos) *HttpApiDeployConfig {
	s.EnvDomainInfos = v
	return s
}

func (s *HttpApiDeployConfig) SetEnvironmentId(v string) *HttpApiDeployConfig {
	s.EnvironmentId = &v
	return s
}

func (s *HttpApiDeployConfig) SetGatewayId(v string) *HttpApiDeployConfig {
	s.GatewayId = &v
	return s
}

func (s *HttpApiDeployConfig) SetGatewayInfo(v *GatewayInfo) *HttpApiDeployConfig {
	s.GatewayInfo = v
	return s
}

func (s *HttpApiDeployConfig) SetGatewayType(v string) *HttpApiDeployConfig {
	s.GatewayType = &v
	return s
}

func (s *HttpApiDeployConfig) SetMock(v *HttpApiMockContract) *HttpApiDeployConfig {
	s.Mock = v
	return s
}

func (s *HttpApiDeployConfig) SetPolicyConfigs(v []*HttpApiPolicyConfigs) *HttpApiDeployConfig {
	s.PolicyConfigs = v
	return s
}

func (s *HttpApiDeployConfig) SetRestApiRouteMode(v string) *HttpApiDeployConfig {
	s.RestApiRouteMode = &v
	return s
}

func (s *HttpApiDeployConfig) SetRouteBackend(v *Backend) *HttpApiDeployConfig {
	s.RouteBackend = v
	return s
}

func (s *HttpApiDeployConfig) SetServiceConfigs(v []*HttpApiDeployConfigServiceConfigs) *HttpApiDeployConfig {
	s.ServiceConfigs = v
	return s
}

func (s *HttpApiDeployConfig) SetSubDomains(v []*HttpApiDeployConfigSubDomains) *HttpApiDeployConfig {
	s.SubDomains = v
	return s
}

func (s *HttpApiDeployConfig) SetSystemModelTiers(v []*string) *HttpApiDeployConfig {
	s.SystemModelTiers = v
	return s
}

func (s *HttpApiDeployConfig) SetTaskDifficultyRouting(v *TaskDifficultyRouting) *HttpApiDeployConfig {
	s.TaskDifficultyRouting = v
	return s
}

func (s *HttpApiDeployConfig) SetTaskScenarioRouting(v *TaskScenarioRouting) *HttpApiDeployConfig {
	s.TaskScenarioRouting = v
	return s
}

func (s *HttpApiDeployConfig) Validate() error {
	if s.CustomDomainInfos != nil {
		for _, item := range s.CustomDomainInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DfpConfig != nil {
		if err := s.DfpConfig.Validate(); err != nil {
			return err
		}
	}
	if s.EnvDomainInfos != nil {
		for _, item := range s.EnvDomainInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.GatewayInfo != nil {
		if err := s.GatewayInfo.Validate(); err != nil {
			return err
		}
	}
	if s.Mock != nil {
		if err := s.Mock.Validate(); err != nil {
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
	if s.RouteBackend != nil {
		if err := s.RouteBackend.Validate(); err != nil {
			return err
		}
	}
	if s.ServiceConfigs != nil {
		for _, item := range s.ServiceConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SubDomains != nil {
		for _, item := range s.SubDomains {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TaskDifficultyRouting != nil {
		if err := s.TaskDifficultyRouting.Validate(); err != nil {
			return err
		}
	}
	if s.TaskScenarioRouting != nil {
		if err := s.TaskScenarioRouting.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type HttpApiDeployConfigCustomDomainInfos struct {
	// The domain ID.
	//
	// example:
	//
	// d-cshee6dlhtgk******
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// hello-server.com
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The protocol.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpApiDeployConfigCustomDomainInfos) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigCustomDomainInfos) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigCustomDomainInfos) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpApiDeployConfigCustomDomainInfos) GetName() *string {
	return s.Name
}

func (s *HttpApiDeployConfigCustomDomainInfos) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpApiDeployConfigCustomDomainInfos) SetDomainId(v string) *HttpApiDeployConfigCustomDomainInfos {
	s.DomainId = &v
	return s
}

func (s *HttpApiDeployConfigCustomDomainInfos) SetName(v string) *HttpApiDeployConfigCustomDomainInfos {
	s.Name = &v
	return s
}

func (s *HttpApiDeployConfigCustomDomainInfos) SetProtocol(v string) *HttpApiDeployConfigCustomDomainInfos {
	s.Protocol = &v
	return s
}

func (s *HttpApiDeployConfigCustomDomainInfos) Validate() error {
	return dara.Validate(s)
}

type HttpApiDeployConfigDfpConfig struct {
	// The imported ExtProc gRPC service ID. This is required when creating a REST operation or ModelAPI. During an update, it must match the service currently bound to the resource.
	//
	// example:
	//
	// svc-cr8k0udlhtgt80sh7png
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s HttpApiDeployConfigDfpConfig) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigDfpConfig) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigDfpConfig) GetServiceId() *string {
	return s.ServiceId
}

func (s *HttpApiDeployConfigDfpConfig) SetServiceId(v string) *HttpApiDeployConfigDfpConfig {
	s.ServiceId = &v
	return s
}

func (s *HttpApiDeployConfigDfpConfig) Validate() error {
	return dara.Validate(s)
}

type HttpApiDeployConfigEnvDomainInfos struct {
	// The domain ID.
	//
	// example:
	//
	// d-env-xxx
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// api.example.com
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The protocol.
	//
	// example:
	//
	// HTTPS
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpApiDeployConfigEnvDomainInfos) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigEnvDomainInfos) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigEnvDomainInfos) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpApiDeployConfigEnvDomainInfos) GetName() *string {
	return s.Name
}

func (s *HttpApiDeployConfigEnvDomainInfos) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpApiDeployConfigEnvDomainInfos) SetDomainId(v string) *HttpApiDeployConfigEnvDomainInfos {
	s.DomainId = &v
	return s
}

func (s *HttpApiDeployConfigEnvDomainInfos) SetName(v string) *HttpApiDeployConfigEnvDomainInfos {
	s.Name = &v
	return s
}

func (s *HttpApiDeployConfigEnvDomainInfos) SetProtocol(v string) *HttpApiDeployConfigEnvDomainInfos {
	s.Protocol = &v
	return s
}

func (s *HttpApiDeployConfigEnvDomainInfos) Validate() error {
	return dara.Validate(s)
}

type HttpApiDeployConfigServiceConfigs struct {
	// The capability tier for intelligent routing candidates. Specify this only when the publish scenario is AiAutoRouter. Valid values: economy, standard, and premium.
	//
	// example:
	//
	// standard
	CapabilityTier *string `json:"capabilityTier,omitempty" xml:"capabilityTier,omitempty"`
	// The gateway service ID.
	//
	// example:
	//
	// gw-svc-abc123
	GatewayServiceId *string `json:"gatewayServiceId,omitempty" xml:"gatewayServiceId,omitempty"`
	// The intent code.
	//
	// example:
	//
	// INQUIRY
	IntentCode *string `json:"intentCode,omitempty" xml:"intentCode,omitempty"`
	// The matching conditions.
	Match *HttpApiBackendMatchConditions `json:"match,omitempty" xml:"match,omitempty"`
	// The model name.
	//
	// example:
	//
	// qwen-max
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The model name matching rule.
	//
	// example:
	//
	// qwen-*
	ModelNamePattern *string `json:"modelNamePattern,omitempty" xml:"modelNamePattern,omitempty"`
	// The multi-service routing strategy type.
	//
	// example:
	//
	// ByWeight
	MultiServiceRouteStrategy *string `json:"multiServiceRouteStrategy,omitempty" xml:"multiServiceRouteStrategy,omitempty"`
	// The service display name.
	//
	// example:
	//
	// Qwen-Max-Service
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The observability metric routing configuration.
	//
	// if can be null:
	// true
	ObservabilityRouteConfig *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig `json:"observabilityRouteConfig,omitempty" xml:"observabilityRouteConfig,omitempty" type:"Struct"`
	// The service port number.
	//
	// example:
	//
	// 80
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The service protocol (HTTP/HTTPS).
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The service ID.
	//
	// example:
	//
	// svc-xxx
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The service version tag.
	//
	// example:
	//
	// V2
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The service weight.
	//
	// example:
	//
	// 100
	Weight *int64 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s HttpApiDeployConfigServiceConfigs) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigServiceConfigs) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigServiceConfigs) GetCapabilityTier() *string {
	return s.CapabilityTier
}

func (s *HttpApiDeployConfigServiceConfigs) GetGatewayServiceId() *string {
	return s.GatewayServiceId
}

func (s *HttpApiDeployConfigServiceConfigs) GetIntentCode() *string {
	return s.IntentCode
}

func (s *HttpApiDeployConfigServiceConfigs) GetMatch() *HttpApiBackendMatchConditions {
	return s.Match
}

func (s *HttpApiDeployConfigServiceConfigs) GetModelName() *string {
	return s.ModelName
}

func (s *HttpApiDeployConfigServiceConfigs) GetModelNamePattern() *string {
	return s.ModelNamePattern
}

func (s *HttpApiDeployConfigServiceConfigs) GetMultiServiceRouteStrategy() *string {
	return s.MultiServiceRouteStrategy
}

func (s *HttpApiDeployConfigServiceConfigs) GetName() *string {
	return s.Name
}

func (s *HttpApiDeployConfigServiceConfigs) GetObservabilityRouteConfig() *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig {
	return s.ObservabilityRouteConfig
}

func (s *HttpApiDeployConfigServiceConfigs) GetPort() *int32 {
	return s.Port
}

func (s *HttpApiDeployConfigServiceConfigs) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpApiDeployConfigServiceConfigs) GetServiceId() *string {
	return s.ServiceId
}

func (s *HttpApiDeployConfigServiceConfigs) GetVersion() *string {
	return s.Version
}

func (s *HttpApiDeployConfigServiceConfigs) GetWeight() *int64 {
	return s.Weight
}

func (s *HttpApiDeployConfigServiceConfigs) SetCapabilityTier(v string) *HttpApiDeployConfigServiceConfigs {
	s.CapabilityTier = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetGatewayServiceId(v string) *HttpApiDeployConfigServiceConfigs {
	s.GatewayServiceId = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetIntentCode(v string) *HttpApiDeployConfigServiceConfigs {
	s.IntentCode = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetMatch(v *HttpApiBackendMatchConditions) *HttpApiDeployConfigServiceConfigs {
	s.Match = v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetModelName(v string) *HttpApiDeployConfigServiceConfigs {
	s.ModelName = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetModelNamePattern(v string) *HttpApiDeployConfigServiceConfigs {
	s.ModelNamePattern = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetMultiServiceRouteStrategy(v string) *HttpApiDeployConfigServiceConfigs {
	s.MultiServiceRouteStrategy = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetName(v string) *HttpApiDeployConfigServiceConfigs {
	s.Name = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetObservabilityRouteConfig(v *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) *HttpApiDeployConfigServiceConfigs {
	s.ObservabilityRouteConfig = v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetPort(v int32) *HttpApiDeployConfigServiceConfigs {
	s.Port = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetProtocol(v string) *HttpApiDeployConfigServiceConfigs {
	s.Protocol = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetServiceId(v string) *HttpApiDeployConfigServiceConfigs {
	s.ServiceId = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetVersion(v string) *HttpApiDeployConfigServiceConfigs {
	s.Version = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) SetWeight(v int64) *HttpApiDeployConfigServiceConfigs {
	s.Weight = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigs) Validate() error {
	if s.Match != nil {
		if err := s.Match.Validate(); err != nil {
			return err
		}
	}
	if s.ObservabilityRouteConfig != nil {
		if err := s.ObservabilityRouteConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type HttpApiDeployConfigServiceConfigsObservabilityRouteConfig struct {
	// The routing mode.
	//
	// example:
	//
	// LeastBusy
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The queue size.
	//
	// example:
	//
	// 100
	QueueSize *int32 `json:"queueSize,omitempty" xml:"queueSize,omitempty"`
	// The maximum traffic proportion for a single service.
	//
	// example:
	//
	// 0.8
	RateLimit *float32 `json:"rateLimit,omitempty" xml:"rateLimit,omitempty"`
}

func (s HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) GetMode() *string {
	return s.Mode
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) GetQueueSize() *int32 {
	return s.QueueSize
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) GetRateLimit() *float32 {
	return s.RateLimit
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) SetMode(v string) *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig {
	s.Mode = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) SetQueueSize(v int32) *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig {
	s.QueueSize = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) SetRateLimit(v float32) *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig {
	s.RateLimit = &v
	return s
}

func (s *HttpApiDeployConfigServiceConfigsObservabilityRouteConfig) Validate() error {
	return dara.Validate(s)
}

type HttpApiDeployConfigSubDomains struct {
	// The domain ID.
	//
	// example:
	//
	// d-csmn42um******
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The domain name.
	//
	// example:
	//
	// test
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network type.
	//
	// example:
	//
	// Intranet
	NetworkType *string `json:"networkType,omitempty" xml:"networkType,omitempty"`
	// The protocol.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s HttpApiDeployConfigSubDomains) String() string {
	return dara.Prettify(s)
}

func (s HttpApiDeployConfigSubDomains) GoString() string {
	return s.String()
}

func (s *HttpApiDeployConfigSubDomains) GetDomainId() *string {
	return s.DomainId
}

func (s *HttpApiDeployConfigSubDomains) GetName() *string {
	return s.Name
}

func (s *HttpApiDeployConfigSubDomains) GetNetworkType() *string {
	return s.NetworkType
}

func (s *HttpApiDeployConfigSubDomains) GetProtocol() *string {
	return s.Protocol
}

func (s *HttpApiDeployConfigSubDomains) SetDomainId(v string) *HttpApiDeployConfigSubDomains {
	s.DomainId = &v
	return s
}

func (s *HttpApiDeployConfigSubDomains) SetName(v string) *HttpApiDeployConfigSubDomains {
	s.Name = &v
	return s
}

func (s *HttpApiDeployConfigSubDomains) SetNetworkType(v string) *HttpApiDeployConfigSubDomains {
	s.NetworkType = &v
	return s
}

func (s *HttpApiDeployConfigSubDomains) SetProtocol(v string) *HttpApiDeployConfigSubDomains {
	s.Protocol = &v
	return s
}

func (s *HttpApiDeployConfigSubDomains) Validate() error {
	return dara.Validate(s)
}
