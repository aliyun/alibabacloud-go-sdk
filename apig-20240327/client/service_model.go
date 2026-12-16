// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iService interface {
	dara.Model
	String() string
	GoString() string
	SetAddresses(v []*string) *Service
	GetAddresses() []*string
	SetAgentServiceConfig(v *AgentServiceConfig) *Service
	GetAgentServiceConfig() *AgentServiceConfig
	SetAiServiceConfig(v *AiServiceConfig) *Service
	GetAiServiceConfig() *AiServiceConfig
	SetCreateTimestamp(v int64) *Service
	GetCreateTimestamp() *int64
	SetDnsServers(v []*string) *Service
	GetDnsServers() []*string
	SetExpressType(v string) *Service
	GetExpressType() *string
	SetGatewayId(v string) *Service
	GetGatewayId() *string
	SetGroupName(v string) *Service
	GetGroupName() *string
	SetHealthCheck(v *ServiceHealthCheck) *Service
	GetHealthCheck() *ServiceHealthCheck
	SetHealthStatus(v string) *Service
	GetHealthStatus() *string
	SetHealthyPanicThreshold(v float32) *Service
	GetHealthyPanicThreshold() *float32
	SetLabelDetails(v []*LabelDetail) *Service
	GetLabelDetails() []*LabelDetail
	SetModelProviderId(v string) *Service
	GetModelProviderId() *string
	SetName(v string) *Service
	GetName() *string
	SetNamespace(v string) *Service
	GetNamespace() *string
	SetOutlierDetection(v *ServiceOutlierDetection) *Service
	GetOutlierDetection() *ServiceOutlierDetection
	SetOutlierEndpoints(v []*string) *Service
	GetOutlierEndpoints() []*string
	SetPorts(v []*ServicePorts) *Service
	GetPorts() []*ServicePorts
	SetProtocol(v string) *Service
	GetProtocol() *string
	SetQualifier(v string) *Service
	GetQualifier() *string
	SetResourceGroupId(v string) *Service
	GetResourceGroupId() *string
	SetRuntimeDetailErrorCode(v string) *Service
	GetRuntimeDetailErrorCode() *string
	SetRuntimeDetailStatus(v string) *Service
	GetRuntimeDetailStatus() *string
	SetServiceFQDN(v string) *Service
	GetServiceFQDN() *string
	SetServiceId(v string) *Service
	GetServiceId() *string
	SetServiceMetaData(v *ServiceServiceMetaData) *Service
	GetServiceMetaData() *ServiceServiceMetaData
	SetSourceType(v string) *Service
	GetSourceType() *string
	SetUnhealthyEndpoints(v []*string) *Service
	GetUnhealthyEndpoints() []*string
	SetUpdateTimestamp(v int64) *Service
	GetUpdateTimestamp() *int64
	SetUseSocks5Proxy(v bool) *Service
	GetUseSocks5Proxy() *bool
	SetVersions(v []*ServiceVersions) *Service
	GetVersions() []*ServiceVersions
}

type Service struct {
	// The address information, such as an IP address or domain name list.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The agent service configuration.
	AgentServiceConfig *AgentServiceConfig `json:"agentServiceConfig,omitempty" xml:"agentServiceConfig,omitempty"`
	// The AI service configuration.
	AiServiceConfig *AiServiceConfig `json:"aiServiceConfig,omitempty" xml:"aiServiceConfig,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1725617840096
	CreateTimestamp *int64 `json:"createTimestamp,omitempty" xml:"createTimestamp,omitempty"`
	// The list of DNS servers.
	DnsServers []*string `json:"dnsServers,omitempty" xml:"dnsServers,omitempty" type:"Repeated"`
	// The CloudFlow execution method.
	//
	// example:
	//
	// StartExecution
	ExpressType *string `json:"expressType,omitempty" xml:"expressType,omitempty"`
	// The gateway instance ID.
	//
	// example:
	//
	// gw-xxxx
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The service group name.
	//
	// example:
	//
	// publich
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// The health check configuration.
	HealthCheck *ServiceHealthCheck `json:"healthCheck,omitempty" xml:"healthCheck,omitempty"`
	// The health check status. Valid values: Healthy and Unhealthy.
	//
	// example:
	//
	// Healthy
	HealthStatus *string `json:"healthStatus,omitempty" xml:"healthStatus,omitempty"`
	// The healthy panic threshold.
	//
	// example:
	//
	// 1
	HealthyPanicThreshold *float32 `json:"healthyPanicThreshold,omitempty" xml:"healthyPanicThreshold,omitempty"`
	// The label information of the service.
	LabelDetails []*LabelDetail `json:"labelDetails,omitempty" xml:"labelDetails,omitempty" type:"Repeated"`
	// The model provider resource ID.
	//
	// example:
	//
	// mp-xxxx
	ModelProviderId *string `json:"modelProviderId,omitempty" xml:"modelProviderId,omitempty"`
	// The service name.
	//
	// example:
	//
	// user-service
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The namespace.
	//
	// example:
	//
	// PUBLIC
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The outlier instance ejection configuration.
	OutlierDetection *ServiceOutlierDetection `json:"outlierDetection,omitempty" xml:"outlierDetection,omitempty" type:"Struct"`
	// The ejected endpoints.
	OutlierEndpoints []*string `json:"outlierEndpoints,omitempty" xml:"outlierEndpoints,omitempty" type:"Repeated"`
	// The list of port information.
	Ports []*ServicePorts `json:"ports,omitempty" xml:"ports,omitempty" type:"Repeated"`
	// The Terms of Service.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The function qualifier.
	//
	// example:
	//
	// LATEST
	Qualifier *string `json:"qualifier,omitempty" xml:"qualifier,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-xxx
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The masked error code in the runtime details.
	//
	// example:
	//
	// RuntimeEndpointTimeout
	RuntimeDetailErrorCode *string `json:"runtimeDetailErrorCode,omitempty" xml:"runtimeDetailErrorCode,omitempty"`
	// The runtime detail status.
	//
	// example:
	//
	// Available
	RuntimeDetailStatus *string `json:"runtimeDetailStatus,omitempty" xml:"runtimeDetailStatus,omitempty"`
	// The fully qualified domain name (FQDN) of the service.
	//
	// example:
	//
	// order-service.default.svc.cluster.local
	ServiceFQDN *string `json:"serviceFQDN,omitempty" xml:"serviceFQDN,omitempty"`
	// The unique service ID.
	//
	// example:
	//
	// svc-cr6pk4tlhtgm***
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
	// The ExtProc reference status in the service list. This parameter is not returned if the relationship read fails.
	ServiceMetaData *ServiceServiceMetaData `json:"serviceMetaData,omitempty" xml:"serviceMetaData,omitempty" type:"Struct"`
	// The service source type.
	//
	// example:
	//
	// MSE_NACOS
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The unhealthy endpoints.
	UnhealthyEndpoints []*string `json:"unhealthyEndpoints,omitempty" xml:"unhealthyEndpoints,omitempty" type:"Repeated"`
	// The update time.
	//
	// example:
	//
	// 1725868548440
	UpdateTimestamp *int64 `json:"updateTimestamp,omitempty" xml:"updateTimestamp,omitempty"`
	// Specifies whether to access backend services through a VPC. If this parameter is not returned, the historical egress rules are used.
	UseSocks5Proxy *bool `json:"useSocks5Proxy,omitempty" xml:"useSocks5Proxy,omitempty"`
	// The list of service versions.
	Versions []*ServiceVersions `json:"versions,omitempty" xml:"versions,omitempty" type:"Repeated"`
}

func (s Service) String() string {
	return dara.Prettify(s)
}

func (s Service) GoString() string {
	return s.String()
}

func (s *Service) GetAddresses() []*string {
	return s.Addresses
}

func (s *Service) GetAgentServiceConfig() *AgentServiceConfig {
	return s.AgentServiceConfig
}

func (s *Service) GetAiServiceConfig() *AiServiceConfig {
	return s.AiServiceConfig
}

func (s *Service) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *Service) GetDnsServers() []*string {
	return s.DnsServers
}

func (s *Service) GetExpressType() *string {
	return s.ExpressType
}

func (s *Service) GetGatewayId() *string {
	return s.GatewayId
}

func (s *Service) GetGroupName() *string {
	return s.GroupName
}

func (s *Service) GetHealthCheck() *ServiceHealthCheck {
	return s.HealthCheck
}

func (s *Service) GetHealthStatus() *string {
	return s.HealthStatus
}

func (s *Service) GetHealthyPanicThreshold() *float32 {
	return s.HealthyPanicThreshold
}

func (s *Service) GetLabelDetails() []*LabelDetail {
	return s.LabelDetails
}

func (s *Service) GetModelProviderId() *string {
	return s.ModelProviderId
}

func (s *Service) GetName() *string {
	return s.Name
}

func (s *Service) GetNamespace() *string {
	return s.Namespace
}

func (s *Service) GetOutlierDetection() *ServiceOutlierDetection {
	return s.OutlierDetection
}

func (s *Service) GetOutlierEndpoints() []*string {
	return s.OutlierEndpoints
}

func (s *Service) GetPorts() []*ServicePorts {
	return s.Ports
}

func (s *Service) GetProtocol() *string {
	return s.Protocol
}

func (s *Service) GetQualifier() *string {
	return s.Qualifier
}

func (s *Service) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *Service) GetRuntimeDetailErrorCode() *string {
	return s.RuntimeDetailErrorCode
}

func (s *Service) GetRuntimeDetailStatus() *string {
	return s.RuntimeDetailStatus
}

func (s *Service) GetServiceFQDN() *string {
	return s.ServiceFQDN
}

func (s *Service) GetServiceId() *string {
	return s.ServiceId
}

func (s *Service) GetServiceMetaData() *ServiceServiceMetaData {
	return s.ServiceMetaData
}

func (s *Service) GetSourceType() *string {
	return s.SourceType
}

func (s *Service) GetUnhealthyEndpoints() []*string {
	return s.UnhealthyEndpoints
}

func (s *Service) GetUpdateTimestamp() *int64 {
	return s.UpdateTimestamp
}

func (s *Service) GetUseSocks5Proxy() *bool {
	return s.UseSocks5Proxy
}

func (s *Service) GetVersions() []*ServiceVersions {
	return s.Versions
}

func (s *Service) SetAddresses(v []*string) *Service {
	s.Addresses = v
	return s
}

func (s *Service) SetAgentServiceConfig(v *AgentServiceConfig) *Service {
	s.AgentServiceConfig = v
	return s
}

func (s *Service) SetAiServiceConfig(v *AiServiceConfig) *Service {
	s.AiServiceConfig = v
	return s
}

func (s *Service) SetCreateTimestamp(v int64) *Service {
	s.CreateTimestamp = &v
	return s
}

func (s *Service) SetDnsServers(v []*string) *Service {
	s.DnsServers = v
	return s
}

func (s *Service) SetExpressType(v string) *Service {
	s.ExpressType = &v
	return s
}

func (s *Service) SetGatewayId(v string) *Service {
	s.GatewayId = &v
	return s
}

func (s *Service) SetGroupName(v string) *Service {
	s.GroupName = &v
	return s
}

func (s *Service) SetHealthCheck(v *ServiceHealthCheck) *Service {
	s.HealthCheck = v
	return s
}

func (s *Service) SetHealthStatus(v string) *Service {
	s.HealthStatus = &v
	return s
}

func (s *Service) SetHealthyPanicThreshold(v float32) *Service {
	s.HealthyPanicThreshold = &v
	return s
}

func (s *Service) SetLabelDetails(v []*LabelDetail) *Service {
	s.LabelDetails = v
	return s
}

func (s *Service) SetModelProviderId(v string) *Service {
	s.ModelProviderId = &v
	return s
}

func (s *Service) SetName(v string) *Service {
	s.Name = &v
	return s
}

func (s *Service) SetNamespace(v string) *Service {
	s.Namespace = &v
	return s
}

func (s *Service) SetOutlierDetection(v *ServiceOutlierDetection) *Service {
	s.OutlierDetection = v
	return s
}

func (s *Service) SetOutlierEndpoints(v []*string) *Service {
	s.OutlierEndpoints = v
	return s
}

func (s *Service) SetPorts(v []*ServicePorts) *Service {
	s.Ports = v
	return s
}

func (s *Service) SetProtocol(v string) *Service {
	s.Protocol = &v
	return s
}

func (s *Service) SetQualifier(v string) *Service {
	s.Qualifier = &v
	return s
}

func (s *Service) SetResourceGroupId(v string) *Service {
	s.ResourceGroupId = &v
	return s
}

func (s *Service) SetRuntimeDetailErrorCode(v string) *Service {
	s.RuntimeDetailErrorCode = &v
	return s
}

func (s *Service) SetRuntimeDetailStatus(v string) *Service {
	s.RuntimeDetailStatus = &v
	return s
}

func (s *Service) SetServiceFQDN(v string) *Service {
	s.ServiceFQDN = &v
	return s
}

func (s *Service) SetServiceId(v string) *Service {
	s.ServiceId = &v
	return s
}

func (s *Service) SetServiceMetaData(v *ServiceServiceMetaData) *Service {
	s.ServiceMetaData = v
	return s
}

func (s *Service) SetSourceType(v string) *Service {
	s.SourceType = &v
	return s
}

func (s *Service) SetUnhealthyEndpoints(v []*string) *Service {
	s.UnhealthyEndpoints = v
	return s
}

func (s *Service) SetUpdateTimestamp(v int64) *Service {
	s.UpdateTimestamp = &v
	return s
}

func (s *Service) SetUseSocks5Proxy(v bool) *Service {
	s.UseSocks5Proxy = &v
	return s
}

func (s *Service) SetVersions(v []*ServiceVersions) *Service {
	s.Versions = v
	return s
}

func (s *Service) Validate() error {
	if s.AgentServiceConfig != nil {
		if err := s.AgentServiceConfig.Validate(); err != nil {
			return err
		}
	}
	if s.AiServiceConfig != nil {
		if err := s.AiServiceConfig.Validate(); err != nil {
			return err
		}
	}
	if s.HealthCheck != nil {
		if err := s.HealthCheck.Validate(); err != nil {
			return err
		}
	}
	if s.LabelDetails != nil {
		for _, item := range s.LabelDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutlierDetection != nil {
		if err := s.OutlierDetection.Validate(); err != nil {
			return err
		}
	}
	if s.Ports != nil {
		for _, item := range s.Ports {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServiceMetaData != nil {
		if err := s.ServiceMetaData.Validate(); err != nil {
			return err
		}
	}
	if s.Versions != nil {
		for _, item := range s.Versions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ServiceOutlierDetection struct {
	// The base ejection time in seconds. Valid values: 1 to 3600.
	//
	// example:
	//
	// 30
	BaseEjectionTime *int32 `json:"baseEjectionTime,omitempty" xml:"baseEjectionTime,omitempty"`
	// Specifies whether to enable the feature.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The minimum number of hosts. The value must be greater than or equal to 0.
	//
	// example:
	//
	// 1
	FailurePercentageMinimumHosts *int32 `json:"failurePercentageMinimumHosts,omitempty" xml:"failurePercentageMinimumHosts,omitempty"`
	// The failure percentage threshold. Valid values: 1 to 100.
	//
	// example:
	//
	// 80
	FailurePercentageThreshold *int32 `json:"failurePercentageThreshold,omitempty" xml:"failurePercentageThreshold,omitempty"`
	// The detection interval in seconds. Valid values: 1 to 3600.
	//
	// example:
	//
	// 30
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
}

func (s ServiceOutlierDetection) String() string {
	return dara.Prettify(s)
}

func (s ServiceOutlierDetection) GoString() string {
	return s.String()
}

func (s *ServiceOutlierDetection) GetBaseEjectionTime() *int32 {
	return s.BaseEjectionTime
}

func (s *ServiceOutlierDetection) GetEnable() *bool {
	return s.Enable
}

func (s *ServiceOutlierDetection) GetFailurePercentageMinimumHosts() *int32 {
	return s.FailurePercentageMinimumHosts
}

func (s *ServiceOutlierDetection) GetFailurePercentageThreshold() *int32 {
	return s.FailurePercentageThreshold
}

func (s *ServiceOutlierDetection) GetInterval() *int32 {
	return s.Interval
}

func (s *ServiceOutlierDetection) SetBaseEjectionTime(v int32) *ServiceOutlierDetection {
	s.BaseEjectionTime = &v
	return s
}

func (s *ServiceOutlierDetection) SetEnable(v bool) *ServiceOutlierDetection {
	s.Enable = &v
	return s
}

func (s *ServiceOutlierDetection) SetFailurePercentageMinimumHosts(v int32) *ServiceOutlierDetection {
	s.FailurePercentageMinimumHosts = &v
	return s
}

func (s *ServiceOutlierDetection) SetFailurePercentageThreshold(v int32) *ServiceOutlierDetection {
	s.FailurePercentageThreshold = &v
	return s
}

func (s *ServiceOutlierDetection) SetInterval(v int32) *ServiceOutlierDetection {
	s.Interval = &v
	return s
}

func (s *ServiceOutlierDetection) Validate() error {
	return dara.Validate(s)
}

type ServicePorts struct {
	// The port name.
	//
	// example:
	//
	// user-service
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The port number.
	//
	// example:
	//
	// 8080
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The protocol. Valid values: TCP and UDP.
	//
	// example:
	//
	// TCP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s ServicePorts) String() string {
	return dara.Prettify(s)
}

func (s ServicePorts) GoString() string {
	return s.String()
}

func (s *ServicePorts) GetName() *string {
	return s.Name
}

func (s *ServicePorts) GetPort() *int32 {
	return s.Port
}

func (s *ServicePorts) GetProtocol() *string {
	return s.Protocol
}

func (s *ServicePorts) SetName(v string) *ServicePorts {
	s.Name = &v
	return s
}

func (s *ServicePorts) SetPort(v int32) *ServicePorts {
	s.Port = &v
	return s
}

func (s *ServicePorts) SetProtocol(v string) *ServicePorts {
	s.Protocol = &v
	return s
}

func (s *ServicePorts) Validate() error {
	return dara.Validate(s)
}

type ServiceServiceMetaData struct {
	// Specifies whether the current service is referenced by the explicit DFP ExtProc binding of the gateway.
	DfpReferenced *bool `json:"dfpReferenced,omitempty" xml:"dfpReferenced,omitempty"`
	// Specifies whether the current service is referenced by the ExtProc configuration of the same user and gateway.
	ExtProc *bool `json:"extProc,omitempty" xml:"extProc,omitempty"`
}

func (s ServiceServiceMetaData) String() string {
	return dara.Prettify(s)
}

func (s ServiceServiceMetaData) GoString() string {
	return s.String()
}

func (s *ServiceServiceMetaData) GetDfpReferenced() *bool {
	return s.DfpReferenced
}

func (s *ServiceServiceMetaData) GetExtProc() *bool {
	return s.ExtProc
}

func (s *ServiceServiceMetaData) SetDfpReferenced(v bool) *ServiceServiceMetaData {
	s.DfpReferenced = &v
	return s
}

func (s *ServiceServiceMetaData) SetExtProc(v bool) *ServiceServiceMetaData {
	s.ExtProc = &v
	return s
}

func (s *ServiceServiceMetaData) Validate() error {
	return dara.Validate(s)
}

type ServiceVersions struct {
	// The list of version labels.
	Labels []*ServiceVersionsLabels `json:"labels,omitempty" xml:"labels,omitempty" type:"Repeated"`
	// The version name.
	//
	// example:
	//
	// v1
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ServiceVersions) String() string {
	return dara.Prettify(s)
}

func (s ServiceVersions) GoString() string {
	return s.String()
}

func (s *ServiceVersions) GetLabels() []*ServiceVersionsLabels {
	return s.Labels
}

func (s *ServiceVersions) GetName() *string {
	return s.Name
}

func (s *ServiceVersions) SetLabels(v []*ServiceVersionsLabels) *ServiceVersions {
	s.Labels = v
	return s
}

func (s *ServiceVersions) SetName(v string) *ServiceVersions {
	s.Name = &v
	return s
}

func (s *ServiceVersions) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ServiceVersionsLabels struct {
	// The label key.
	//
	// example:
	//
	// version
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The label value.
	//
	// example:
	//
	// v1
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ServiceVersionsLabels) String() string {
	return dara.Prettify(s)
}

func (s ServiceVersionsLabels) GoString() string {
	return s.String()
}

func (s *ServiceVersionsLabels) GetKey() *string {
	return s.Key
}

func (s *ServiceVersionsLabels) GetValue() *string {
	return s.Value
}

func (s *ServiceVersionsLabels) SetKey(v string) *ServiceVersionsLabels {
	s.Key = &v
	return s
}

func (s *ServiceVersionsLabels) SetValue(v string) *ServiceVersionsLabels {
	s.Value = &v
	return s
}

func (s *ServiceVersionsLabels) Validate() error {
	return dara.Validate(s)
}
