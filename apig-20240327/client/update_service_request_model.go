// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddresses(v []*string) *UpdateServiceRequest
	GetAddresses() []*string
	SetAgentServiceConfig(v *AgentServiceConfig) *UpdateServiceRequest
	GetAgentServiceConfig() *AgentServiceConfig
	SetAiServiceConfig(v *AiServiceConfig) *UpdateServiceRequest
	GetAiServiceConfig() *AiServiceConfig
	SetApiKeyIndexToRemove(v int32) *UpdateServiceRequest
	GetApiKeyIndexToRemove() *int32
	SetApiKeyReferencesToAdd(v []*string) *UpdateServiceRequest
	GetApiKeyReferencesToAdd() []*string
	SetApiKeysToAdd(v []*string) *UpdateServiceRequest
	GetApiKeysToAdd() []*string
	SetDnsServers(v []*string) *UpdateServiceRequest
	GetDnsServers() []*string
	SetExpectedConfigRevision(v string) *UpdateServiceRequest
	GetExpectedConfigRevision() *string
	SetHealthCheckConfig(v *UpdateServiceRequestHealthCheckConfig) *UpdateServiceRequest
	GetHealthCheckConfig() *UpdateServiceRequestHealthCheckConfig
	SetHealthyPanicThreshold(v float32) *UpdateServiceRequest
	GetHealthyPanicThreshold() *float32
	SetModelProviderId(v string) *UpdateServiceRequest
	GetModelProviderId() *string
	SetOutlierDetectionConfig(v *UpdateServiceRequestOutlierDetectionConfig) *UpdateServiceRequest
	GetOutlierDetectionConfig() *UpdateServiceRequestOutlierDetectionConfig
	SetPorts(v []*UpdateServiceRequestPorts) *UpdateServiceRequest
	GetPorts() []*UpdateServiceRequestPorts
	SetProtocol(v string) *UpdateServiceRequest
	GetProtocol() *string
	SetUseSocks5Proxy(v bool) *UpdateServiceRequest
	GetUseSocks5Proxy() *bool
}

type UpdateServiceRequest struct {
	// The list of domain names or static addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The agent service configuration.
	AgentServiceConfig *AgentServiceConfig `json:"agentServiceConfig,omitempty" xml:"agentServiceConfig,omitempty"`
	// The configuration information of the AI service.
	AiServiceConfig *AiServiceConfig `json:"aiServiceConfig,omitempty" xml:"aiServiceConfig,omitempty"`
	// The index of the custom upstream API key to remove from the current configuration. The index starts from 1. You must pass expectedConfigRevision. The order of the remaining keys is retained, and at least one key must be retained.
	//
	// example:
	//
	// 2
	ApiKeyIndexToRemove *int32 `json:"apiKeyIndexToRemove,omitempty" xml:"apiKeyIndexToRemove,omitempty"`
	// The list of Key Management Service (KMS) reference names to append. This parameter is only available in Reference mode. The KMS content is not read.
	//
	// example:
	//
	// ["my-kms-ref"]
	ApiKeyReferencesToAdd []*string `json:"apiKeyReferencesToAdd,omitempty" xml:"apiKeyReferencesToAdd,omitempty" type:"Repeated"`
	// The list of API keys to append. This parameter is only available in the Custom API Key mode for AI services. It must be used with fully masked apiKeys or omitted apiKeys. Existing keys are not read or returned.
	//
	// example:
	//
	// ["sk-example-for-documentation"]
	ApiKeysToAdd []*string `json:"apiKeysToAdd,omitempty" xml:"apiKeysToAdd,omitempty" type:"Repeated"`
	// The DNS server addresses.
	DnsServers []*string `json:"dnsServers,omitempty" xml:"dnsServers,omitempty" type:"Repeated"`
	// The conditional update version for AI services. If this parameter is not passed, it is compatible with legacy calls. If the version changes, Conflict.ServiceConfigurationChanged is returned.
	//
	// example:
	//
	// 7e4f52a9b0c34d16a268e913f5c2087b
	ExpectedConfigRevision *string `json:"expectedConfigRevision,omitempty" xml:"expectedConfigRevision,omitempty"`
	// The health check configuration of the service.
	HealthCheckConfig *UpdateServiceRequestHealthCheckConfig `json:"healthCheckConfig,omitempty" xml:"healthCheckConfig,omitempty" type:"Struct"`
	// The panic threshold for health checks. When the proportion of healthy nodes is higher than this threshold, requests are sent only to healthy nodes. When the proportion is lower than or equal to this threshold, health checks are effectively disabled, and requests are sent to all nodes.
	//
	// example:
	//
	// 80
	HealthyPanicThreshold *float32 `json:"healthyPanicThreshold,omitempty" xml:"healthyPanicThreshold,omitempty"`
	// The ID of the model provider.
	//
	// example:
	//
	// mp-xxx****
	ModelProviderId *string `json:"modelProviderId,omitempty" xml:"modelProviderId,omitempty"`
	// The parameter settings for passive health checks.
	OutlierDetectionConfig *UpdateServiceRequestOutlierDetectionConfig `json:"outlierDetectionConfig,omitempty" xml:"outlierDetectionConfig,omitempty" type:"Struct"`
	// The list of ports listened to by the service.
	Ports []*UpdateServiceRequestPorts `json:"ports,omitempty" xml:"ports,omitempty" type:"Repeated"`
	// The protocol type of the service, such as HTTP.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// Specifies whether to access backend services through a VPC. If omitted, the original setting is retained.
	UseSocks5Proxy *bool `json:"useSocks5Proxy,omitempty" xml:"useSocks5Proxy,omitempty"`
}

func (s UpdateServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateServiceRequest) GoString() string {
	return s.String()
}

func (s *UpdateServiceRequest) GetAddresses() []*string {
	return s.Addresses
}

func (s *UpdateServiceRequest) GetAgentServiceConfig() *AgentServiceConfig {
	return s.AgentServiceConfig
}

func (s *UpdateServiceRequest) GetAiServiceConfig() *AiServiceConfig {
	return s.AiServiceConfig
}

func (s *UpdateServiceRequest) GetApiKeyIndexToRemove() *int32 {
	return s.ApiKeyIndexToRemove
}

func (s *UpdateServiceRequest) GetApiKeyReferencesToAdd() []*string {
	return s.ApiKeyReferencesToAdd
}

func (s *UpdateServiceRequest) GetApiKeysToAdd() []*string {
	return s.ApiKeysToAdd
}

func (s *UpdateServiceRequest) GetDnsServers() []*string {
	return s.DnsServers
}

func (s *UpdateServiceRequest) GetExpectedConfigRevision() *string {
	return s.ExpectedConfigRevision
}

func (s *UpdateServiceRequest) GetHealthCheckConfig() *UpdateServiceRequestHealthCheckConfig {
	return s.HealthCheckConfig
}

func (s *UpdateServiceRequest) GetHealthyPanicThreshold() *float32 {
	return s.HealthyPanicThreshold
}

func (s *UpdateServiceRequest) GetModelProviderId() *string {
	return s.ModelProviderId
}

func (s *UpdateServiceRequest) GetOutlierDetectionConfig() *UpdateServiceRequestOutlierDetectionConfig {
	return s.OutlierDetectionConfig
}

func (s *UpdateServiceRequest) GetPorts() []*UpdateServiceRequestPorts {
	return s.Ports
}

func (s *UpdateServiceRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateServiceRequest) GetUseSocks5Proxy() *bool {
	return s.UseSocks5Proxy
}

func (s *UpdateServiceRequest) SetAddresses(v []*string) *UpdateServiceRequest {
	s.Addresses = v
	return s
}

func (s *UpdateServiceRequest) SetAgentServiceConfig(v *AgentServiceConfig) *UpdateServiceRequest {
	s.AgentServiceConfig = v
	return s
}

func (s *UpdateServiceRequest) SetAiServiceConfig(v *AiServiceConfig) *UpdateServiceRequest {
	s.AiServiceConfig = v
	return s
}

func (s *UpdateServiceRequest) SetApiKeyIndexToRemove(v int32) *UpdateServiceRequest {
	s.ApiKeyIndexToRemove = &v
	return s
}

func (s *UpdateServiceRequest) SetApiKeyReferencesToAdd(v []*string) *UpdateServiceRequest {
	s.ApiKeyReferencesToAdd = v
	return s
}

func (s *UpdateServiceRequest) SetApiKeysToAdd(v []*string) *UpdateServiceRequest {
	s.ApiKeysToAdd = v
	return s
}

func (s *UpdateServiceRequest) SetDnsServers(v []*string) *UpdateServiceRequest {
	s.DnsServers = v
	return s
}

func (s *UpdateServiceRequest) SetExpectedConfigRevision(v string) *UpdateServiceRequest {
	s.ExpectedConfigRevision = &v
	return s
}

func (s *UpdateServiceRequest) SetHealthCheckConfig(v *UpdateServiceRequestHealthCheckConfig) *UpdateServiceRequest {
	s.HealthCheckConfig = v
	return s
}

func (s *UpdateServiceRequest) SetHealthyPanicThreshold(v float32) *UpdateServiceRequest {
	s.HealthyPanicThreshold = &v
	return s
}

func (s *UpdateServiceRequest) SetModelProviderId(v string) *UpdateServiceRequest {
	s.ModelProviderId = &v
	return s
}

func (s *UpdateServiceRequest) SetOutlierDetectionConfig(v *UpdateServiceRequestOutlierDetectionConfig) *UpdateServiceRequest {
	s.OutlierDetectionConfig = v
	return s
}

func (s *UpdateServiceRequest) SetPorts(v []*UpdateServiceRequestPorts) *UpdateServiceRequest {
	s.Ports = v
	return s
}

func (s *UpdateServiceRequest) SetProtocol(v string) *UpdateServiceRequest {
	s.Protocol = &v
	return s
}

func (s *UpdateServiceRequest) SetUseSocks5Proxy(v bool) *UpdateServiceRequest {
	s.UseSocks5Proxy = &v
	return s
}

func (s *UpdateServiceRequest) Validate() error {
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
	if s.HealthCheckConfig != nil {
		if err := s.HealthCheckConfig.Validate(); err != nil {
			return err
		}
	}
	if s.OutlierDetectionConfig != nil {
		if err := s.OutlierDetectionConfig.Validate(); err != nil {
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
	return nil
}

type UpdateServiceRequestHealthCheckConfig struct {
	// Specifies whether to enable health checks for the service.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The list of normal HTTP status codes returned in responses. This parameter is required when the protocol is HTTP.
	ExpectedStatuses []*string `json:"expectedStatuses,omitempty" xml:"expectedStatuses,omitempty" type:"Repeated"`
	// The healthy threshold for health checks.
	//
	// example:
	//
	// 2
	HealthyThreshold *int32 `json:"healthyThreshold,omitempty" xml:"healthyThreshold,omitempty"`
	// The domain name for health checks. This parameter is optional and can be configured when the protocol is HTTP.
	//
	// example:
	//
	// dev.itemcener.com
	HttpHost *string `json:"httpHost,omitempty" xml:"httpHost,omitempty"`
	// The request path for health checks. This parameter is required when the protocol is HTTP.
	//
	// example:
	//
	// /healthz
	HttpPath *string `json:"httpPath,omitempty" xml:"httpPath,omitempty"`
	// The health check interval. Unit: seconds.
	//
	// example:
	//
	// 2
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The protocol used for health checks.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The response timeout period for health checks. Unit: seconds.
	//
	// example:
	//
	// 2
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
	// The unhealthy threshold for health checks.
	//
	// example:
	//
	// 22
	UnhealthyThreshold *int32 `json:"unhealthyThreshold,omitempty" xml:"unhealthyThreshold,omitempty"`
}

func (s UpdateServiceRequestHealthCheckConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServiceRequestHealthCheckConfig) GoString() string {
	return s.String()
}

func (s *UpdateServiceRequestHealthCheckConfig) GetEnable() *bool {
	return s.Enable
}

func (s *UpdateServiceRequestHealthCheckConfig) GetExpectedStatuses() []*string {
	return s.ExpectedStatuses
}

func (s *UpdateServiceRequestHealthCheckConfig) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *UpdateServiceRequestHealthCheckConfig) GetHttpHost() *string {
	return s.HttpHost
}

func (s *UpdateServiceRequestHealthCheckConfig) GetHttpPath() *string {
	return s.HttpPath
}

func (s *UpdateServiceRequestHealthCheckConfig) GetInterval() *int32 {
	return s.Interval
}

func (s *UpdateServiceRequestHealthCheckConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateServiceRequestHealthCheckConfig) GetTimeout() *int32 {
	return s.Timeout
}

func (s *UpdateServiceRequestHealthCheckConfig) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *UpdateServiceRequestHealthCheckConfig) SetEnable(v bool) *UpdateServiceRequestHealthCheckConfig {
	s.Enable = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetExpectedStatuses(v []*string) *UpdateServiceRequestHealthCheckConfig {
	s.ExpectedStatuses = v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetHealthyThreshold(v int32) *UpdateServiceRequestHealthCheckConfig {
	s.HealthyThreshold = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetHttpHost(v string) *UpdateServiceRequestHealthCheckConfig {
	s.HttpHost = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetHttpPath(v string) *UpdateServiceRequestHealthCheckConfig {
	s.HttpPath = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetInterval(v int32) *UpdateServiceRequestHealthCheckConfig {
	s.Interval = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetProtocol(v string) *UpdateServiceRequestHealthCheckConfig {
	s.Protocol = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetTimeout(v int32) *UpdateServiceRequestHealthCheckConfig {
	s.Timeout = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) SetUnhealthyThreshold(v int32) *UpdateServiceRequestHealthCheckConfig {
	s.UnhealthyThreshold = &v
	return s
}

func (s *UpdateServiceRequestHealthCheckConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServiceRequestOutlierDetectionConfig struct {
	// The initial isolation duration after a node is ejected, such as 30 seconds. The isolation time is calculated as k 	- base_ejection_time, where the initial value of k is 1. The isolation time is extended each time the node is ejected by incrementing k by 1. If consecutive health checks are normal, the isolation time is gradually reduced by decrementing k by 1.
	//
	// example:
	//
	// 30
	BaseEjectionTime *int32 `json:"baseEjectionTime,omitempty" xml:"baseEjectionTime,omitempty"`
	// Specifies whether to enable outlier detection.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The panic threshold.
	//
	// When the proportion of healthy nodes in the service is greater than the panic threshold, health checks take effect normally, and requests are sent only to healthy nodes, not to ejected nodes.
	//
	// When the proportion of healthy nodes in the service is less than or equal to the panic threshold, health checks are effectively disabled, and requests are sent to all nodes, including ejected nodes.
	//
	// example:
	//
	// 1
	FailurePercentageMinimumHosts *int32 `json:"failurePercentageMinimumHosts,omitempty" xml:"failurePercentageMinimumHosts,omitempty"`
	// The failure percentage threshold. When the proportion of failed requests for a node reaches this threshold, the system triggers the ejection mechanism for the node.
	//
	// example:
	//
	// 80
	FailurePercentageThreshold *int32 `json:"failurePercentageThreshold,omitempty" xml:"failurePercentageThreshold,omitempty"`
	// The interval for outlier detection. Unit: seconds.
	//
	// example:
	//
	// 30
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
}

func (s UpdateServiceRequestOutlierDetectionConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServiceRequestOutlierDetectionConfig) GoString() string {
	return s.String()
}

func (s *UpdateServiceRequestOutlierDetectionConfig) GetBaseEjectionTime() *int32 {
	return s.BaseEjectionTime
}

func (s *UpdateServiceRequestOutlierDetectionConfig) GetEnable() *bool {
	return s.Enable
}

func (s *UpdateServiceRequestOutlierDetectionConfig) GetFailurePercentageMinimumHosts() *int32 {
	return s.FailurePercentageMinimumHosts
}

func (s *UpdateServiceRequestOutlierDetectionConfig) GetFailurePercentageThreshold() *int32 {
	return s.FailurePercentageThreshold
}

func (s *UpdateServiceRequestOutlierDetectionConfig) GetInterval() *int32 {
	return s.Interval
}

func (s *UpdateServiceRequestOutlierDetectionConfig) SetBaseEjectionTime(v int32) *UpdateServiceRequestOutlierDetectionConfig {
	s.BaseEjectionTime = &v
	return s
}

func (s *UpdateServiceRequestOutlierDetectionConfig) SetEnable(v bool) *UpdateServiceRequestOutlierDetectionConfig {
	s.Enable = &v
	return s
}

func (s *UpdateServiceRequestOutlierDetectionConfig) SetFailurePercentageMinimumHosts(v int32) *UpdateServiceRequestOutlierDetectionConfig {
	s.FailurePercentageMinimumHosts = &v
	return s
}

func (s *UpdateServiceRequestOutlierDetectionConfig) SetFailurePercentageThreshold(v int32) *UpdateServiceRequestOutlierDetectionConfig {
	s.FailurePercentageThreshold = &v
	return s
}

func (s *UpdateServiceRequestOutlierDetectionConfig) SetInterval(v int32) *UpdateServiceRequestOutlierDetectionConfig {
	s.Interval = &v
	return s
}

func (s *UpdateServiceRequestOutlierDetectionConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServiceRequestPorts struct {
	// The name of the service port.
	//
	// example:
	//
	// catalog
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The port number listened to by the service.
	//
	// example:
	//
	// 80
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The protocol used by the port, such as TCP or UDP.
	//
	// example:
	//
	// TCP|UDP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
}

func (s UpdateServiceRequestPorts) String() string {
	return dara.Prettify(s)
}

func (s UpdateServiceRequestPorts) GoString() string {
	return s.String()
}

func (s *UpdateServiceRequestPorts) GetName() *string {
	return s.Name
}

func (s *UpdateServiceRequestPorts) GetPort() *int32 {
	return s.Port
}

func (s *UpdateServiceRequestPorts) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateServiceRequestPorts) SetName(v string) *UpdateServiceRequestPorts {
	s.Name = &v
	return s
}

func (s *UpdateServiceRequestPorts) SetPort(v int32) *UpdateServiceRequestPorts {
	s.Port = &v
	return s
}

func (s *UpdateServiceRequestPorts) SetProtocol(v string) *UpdateServiceRequestPorts {
	s.Protocol = &v
	return s
}

func (s *UpdateServiceRequestPorts) Validate() error {
	return dara.Validate(s)
}
