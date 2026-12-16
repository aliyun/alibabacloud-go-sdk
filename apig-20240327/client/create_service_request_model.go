// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *CreateServiceRequest
	GetGatewayId() *string
	SetResourceGroupId(v string) *CreateServiceRequest
	GetResourceGroupId() *string
	SetServiceConfigs(v []*CreateServiceRequestServiceConfigs) *CreateServiceRequest
	GetServiceConfigs() []*CreateServiceRequestServiceConfigs
	SetSourceType(v string) *CreateServiceRequest
	GetSourceType() *string
	SetClientToken(v string) *CreateServiceRequest
	GetClientToken() *string
}

type CreateServiceRequest struct {
	// The gateway ID.
	//
	// example:
	//
	// gw-cq7l5s5lhtg***
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-xxx
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The list of service configurations. At least one service configuration must be included.
	ServiceConfigs []*CreateServiceRequestServiceConfigs `json:"serviceConfigs,omitempty" xml:"serviceConfigs,omitempty" type:"Repeated"`
	// The service source. Valid values:
	//
	// - MSE_NACOS: Services in MSE Nacos
	//
	// - K8S: Services in a Container Service for Kubernetes cluster
	//
	// - VIP: Fixed address services
	//
	// - DNS: DNS domain name services
	//
	// - FC3: Services in Function Compute
	//
	// - SAE_K8S_SERVICE: SAE Kubernetes services
	//
	// - AI: AI services
	//
	// - AGENT: Agent services
	//
	// example:
	//
	// MSE_NACOS
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// The client token. You can generate a globally unique value (a UUID is recommended) with a maximum length of 64 characters to ensure idempotency. If the first request succeeds, repeated requests with the same ClientToken and identical parameters within approximately 24 hours directly return the serviceIds created in the first request without creating services again. If a repeated request has the same ClientToken but different parameters, the IdempotentParameterMismatch error is returned. If the first request is still being processed, the IdempotentProcessing error is returned. If this parameter is not specified, idempotency control is disabled, and the behavior is consistent with the existing version.
	//
	// example:
	//
	// create-service-client-token-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateServiceRequest) GoString() string {
	return s.String()
}

func (s *CreateServiceRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateServiceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateServiceRequest) GetServiceConfigs() []*CreateServiceRequestServiceConfigs {
	return s.ServiceConfigs
}

func (s *CreateServiceRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateServiceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateServiceRequest) SetGatewayId(v string) *CreateServiceRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateServiceRequest) SetResourceGroupId(v string) *CreateServiceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateServiceRequest) SetServiceConfigs(v []*CreateServiceRequestServiceConfigs) *CreateServiceRequest {
	s.ServiceConfigs = v
	return s
}

func (s *CreateServiceRequest) SetSourceType(v string) *CreateServiceRequest {
	s.SourceType = &v
	return s
}

func (s *CreateServiceRequest) SetClientToken(v string) *CreateServiceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateServiceRequest) Validate() error {
	if s.ServiceConfigs != nil {
		for _, item := range s.ServiceConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateServiceRequestServiceConfigs struct {
	// The list of domain names or fixed addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The Agent service configuration. This parameter is required when sourceType is set to AGENT.
	AgentServiceConfig *AgentServiceConfig `json:"agentServiceConfig,omitempty" xml:"agentServiceConfig,omitempty"`
	// The AI service configuration. This parameter is required when sourceType is set to AI.
	AiServiceConfig *AiServiceConfig `json:"aiServiceConfig,omitempty" xml:"aiServiceConfig,omitempty"`
	// The list of DNS server addresses.
	DnsServers []*string `json:"dnsServers,omitempty" xml:"dnsServers,omitempty" type:"Repeated"`
	// The service expression type, which identifies the special type or mode of the service.
	//
	// example:
	//
	// Standard
	ExpressType *string `json:"expressType,omitempty" xml:"expressType,omitempty"`
	// The service group name. This parameter is required when sourceType is set to MSE_NACOS.
	//
	// example:
	//
	// DEFAULT_GROUP
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// The model provider ID. This parameter is applicable only to AI services.
	//
	// example:
	//
	// mp-xxx****
	ModelProviderId *string `json:"modelProviderId,omitempty" xml:"modelProviderId,omitempty"`
	// The service name. This parameter is required for FC3.
	//
	// example:
	//
	// user-service
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The namespace of the service.
	//
	// - If sourceType is set to K8S, this parameter specifies the namespace where the Kubernetes service resides.
	//
	// - If sourceType is set to MSE_NACOS, this parameter specifies the namespace in Nacos.
	//
	// This parameter is required when sourceType is set to K8S or MSE_NACOS.
	//
	// example:
	//
	// PUBLIC
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The function version or alias.
	//
	// example:
	//
	// LATEST
	Qualifier *string `json:"qualifier,omitempty" xml:"qualifier,omitempty"`
	// The service source ID. This parameter is required in scenarios with multiple Nacos instances.
	//
	// example:
	//
	// nacos-instance-001
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// Specifies whether to access backend services through a VPC. If not specified, the default value is determined by the service type.
	UseSocks5Proxy *bool `json:"useSocks5Proxy,omitempty" xml:"useSocks5Proxy,omitempty"`
	// The validation options, which include configuration options related to service validation.
	ValidationOptions *CreateServiceRequestServiceConfigsValidationOptions `json:"validationOptions,omitempty" xml:"validationOptions,omitempty" type:"Struct"`
}

func (s CreateServiceRequestServiceConfigs) String() string {
	return dara.Prettify(s)
}

func (s CreateServiceRequestServiceConfigs) GoString() string {
	return s.String()
}

func (s *CreateServiceRequestServiceConfigs) GetAddresses() []*string {
	return s.Addresses
}

func (s *CreateServiceRequestServiceConfigs) GetAgentServiceConfig() *AgentServiceConfig {
	return s.AgentServiceConfig
}

func (s *CreateServiceRequestServiceConfigs) GetAiServiceConfig() *AiServiceConfig {
	return s.AiServiceConfig
}

func (s *CreateServiceRequestServiceConfigs) GetDnsServers() []*string {
	return s.DnsServers
}

func (s *CreateServiceRequestServiceConfigs) GetExpressType() *string {
	return s.ExpressType
}

func (s *CreateServiceRequestServiceConfigs) GetGroupName() *string {
	return s.GroupName
}

func (s *CreateServiceRequestServiceConfigs) GetModelProviderId() *string {
	return s.ModelProviderId
}

func (s *CreateServiceRequestServiceConfigs) GetName() *string {
	return s.Name
}

func (s *CreateServiceRequestServiceConfigs) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateServiceRequestServiceConfigs) GetQualifier() *string {
	return s.Qualifier
}

func (s *CreateServiceRequestServiceConfigs) GetSourceId() *string {
	return s.SourceId
}

func (s *CreateServiceRequestServiceConfigs) GetUseSocks5Proxy() *bool {
	return s.UseSocks5Proxy
}

func (s *CreateServiceRequestServiceConfigs) GetValidationOptions() *CreateServiceRequestServiceConfigsValidationOptions {
	return s.ValidationOptions
}

func (s *CreateServiceRequestServiceConfigs) SetAddresses(v []*string) *CreateServiceRequestServiceConfigs {
	s.Addresses = v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetAgentServiceConfig(v *AgentServiceConfig) *CreateServiceRequestServiceConfigs {
	s.AgentServiceConfig = v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetAiServiceConfig(v *AiServiceConfig) *CreateServiceRequestServiceConfigs {
	s.AiServiceConfig = v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetDnsServers(v []*string) *CreateServiceRequestServiceConfigs {
	s.DnsServers = v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetExpressType(v string) *CreateServiceRequestServiceConfigs {
	s.ExpressType = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetGroupName(v string) *CreateServiceRequestServiceConfigs {
	s.GroupName = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetModelProviderId(v string) *CreateServiceRequestServiceConfigs {
	s.ModelProviderId = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetName(v string) *CreateServiceRequestServiceConfigs {
	s.Name = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetNamespace(v string) *CreateServiceRequestServiceConfigs {
	s.Namespace = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetQualifier(v string) *CreateServiceRequestServiceConfigs {
	s.Qualifier = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetSourceId(v string) *CreateServiceRequestServiceConfigs {
	s.SourceId = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetUseSocks5Proxy(v bool) *CreateServiceRequestServiceConfigs {
	s.UseSocks5Proxy = &v
	return s
}

func (s *CreateServiceRequestServiceConfigs) SetValidationOptions(v *CreateServiceRequestServiceConfigsValidationOptions) *CreateServiceRequestServiceConfigs {
	s.ValidationOptions = v
	return s
}

func (s *CreateServiceRequestServiceConfigs) Validate() error {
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
	if s.ValidationOptions != nil {
		if err := s.ValidationOptions.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateServiceRequestServiceConfigsValidationOptions struct {
	// Specifies whether to skip the AI chat completion validation.
	SkipVerifyAIChatCompletion *bool `json:"skipVerifyAIChatCompletion,omitempty" xml:"skipVerifyAIChatCompletion,omitempty"`
}

func (s CreateServiceRequestServiceConfigsValidationOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateServiceRequestServiceConfigsValidationOptions) GoString() string {
	return s.String()
}

func (s *CreateServiceRequestServiceConfigsValidationOptions) GetSkipVerifyAIChatCompletion() *bool {
	return s.SkipVerifyAIChatCompletion
}

func (s *CreateServiceRequestServiceConfigsValidationOptions) SetSkipVerifyAIChatCompletion(v bool) *CreateServiceRequestServiceConfigsValidationOptions {
	s.SkipVerifyAIChatCompletion = &v
	return s
}

func (s *CreateServiceRequestServiceConfigsValidationOptions) Validate() error {
	return dara.Validate(s)
}
