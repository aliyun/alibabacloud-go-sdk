// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateModelConnectionRequestBody) *UpdateModelConnectionRequest
	GetBody() *UpdateModelConnectionRequestBody
	SetClientToken(v string) *UpdateModelConnectionRequest
	GetClientToken() *string
}

type UpdateModelConnectionRequest struct {
	// The request body.
	Body *UpdateModelConnectionRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The client token used for idempotence. This parameter is not supported.
	//
	// example:
	//
	// client-token-1
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateModelConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequest) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequest) GetBody() *UpdateModelConnectionRequestBody {
	return s.Body
}

func (s *UpdateModelConnectionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateModelConnectionRequest) SetBody(v *UpdateModelConnectionRequestBody) *UpdateModelConnectionRequest {
	s.Body = v
	return s
}

func (s *UpdateModelConnectionRequest) SetClientToken(v string) *UpdateModelConnectionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateModelConnectionRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBody struct {
	// The list of API keys used to access the upstream model service. The list must contain at least one non-empty value. When submitted, the provided list completely replaces all existing keys. If omitted or set to null, the original key list is retained.
	ApiKeys []*string `json:"apiKeys,omitempty" xml:"apiKeys,omitempty" type:"Repeated"`
	// The description of the model connection. The maximum length is 255 characters.
	//
	// example:
	//
	// description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The absolute HTTP or HTTPS URL of the upstream model service. The maximum length is 1,024 characters.
	//
	// example:
	//
	// https://dashscope.aliyuncs.com/compatible-mode/v1
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The model governance configurations. Only the policies provided in this request are updated. Omitted policies remain unchanged. The enabled parameter of each policy controls whether the policy is enabled or disabled. When config is provided, it completely replaces the parameters of the policy.
	//
	// if can be null:
	// false
	Governance *UpdateModelConnectionRequestBodyGovernance `json:"governance,omitempty" xml:"governance,omitempty" type:"Struct"`
	// The name of the model connection. The length is 1 to 128 non-whitespace characters.
	//
	// example:
	//
	// name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The model invoke protocol. Currently, only OpenAI/v1 is supported. If the Settings are not provided during model creation for the connection, this default value is used.
	//
	// example:
	//
	// OpenAI/v1
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The model provider type. You can query predefined providers by calling [ListPredefinedModelProviders](https://api.aliyun.com/document/AgentCore/2026-08-04/ListPredefinedModelProviders). Custom, anthropic, and gemini are also supported.
	//
	// example:
	//
	// qwen
	ProviderType *string `json:"providerType,omitempty" xml:"providerType,omitempty"`
}

func (s UpdateModelConnectionRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBody) GetApiKeys() []*string {
	return s.ApiKeys
}

func (s *UpdateModelConnectionRequestBody) GetDescription() *string {
	return s.Description
}

func (s *UpdateModelConnectionRequestBody) GetEndpoint() *string {
	return s.Endpoint
}

func (s *UpdateModelConnectionRequestBody) GetGovernance() *UpdateModelConnectionRequestBodyGovernance {
	return s.Governance
}

func (s *UpdateModelConnectionRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateModelConnectionRequestBody) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdateModelConnectionRequestBody) GetProviderType() *string {
	return s.ProviderType
}

func (s *UpdateModelConnectionRequestBody) SetApiKeys(v []*string) *UpdateModelConnectionRequestBody {
	s.ApiKeys = v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetDescription(v string) *UpdateModelConnectionRequestBody {
	s.Description = &v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetEndpoint(v string) *UpdateModelConnectionRequestBody {
	s.Endpoint = &v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetGovernance(v *UpdateModelConnectionRequestBodyGovernance) *UpdateModelConnectionRequestBody {
	s.Governance = v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetName(v string) *UpdateModelConnectionRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetProtocol(v string) *UpdateModelConnectionRequestBody {
	s.Protocol = &v
	return s
}

func (s *UpdateModelConnectionRequestBody) SetProviderType(v string) *UpdateModelConnectionRequestBody {
	s.ProviderType = &v
	return s
}

func (s *UpdateModelConnectionRequestBody) Validate() error {
	if s.Governance != nil {
		if err := s.Governance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernance struct {
	// The fallback model configuration.
	Fallback *UpdateModelConnectionRequestBodyGovernanceFallback `json:"fallback,omitempty" xml:"fallback,omitempty" type:"Struct"`
	// The basic retry configuration.
	Retry *UpdateModelConnectionRequestBodyGovernanceRetry `json:"retry,omitempty" xml:"retry,omitempty" type:"Struct"`
	// The request timeout configuration.
	Timeout *UpdateModelConnectionRequestBodyGovernanceTimeout `json:"timeout,omitempty" xml:"timeout,omitempty" type:"Struct"`
}

func (s UpdateModelConnectionRequestBodyGovernance) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernance) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernance) GetFallback() *UpdateModelConnectionRequestBodyGovernanceFallback {
	return s.Fallback
}

func (s *UpdateModelConnectionRequestBodyGovernance) GetRetry() *UpdateModelConnectionRequestBodyGovernanceRetry {
	return s.Retry
}

func (s *UpdateModelConnectionRequestBodyGovernance) GetTimeout() *UpdateModelConnectionRequestBodyGovernanceTimeout {
	return s.Timeout
}

func (s *UpdateModelConnectionRequestBodyGovernance) SetFallback(v *UpdateModelConnectionRequestBodyGovernanceFallback) *UpdateModelConnectionRequestBodyGovernance {
	s.Fallback = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernance) SetRetry(v *UpdateModelConnectionRequestBodyGovernanceRetry) *UpdateModelConnectionRequestBodyGovernance {
	s.Retry = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernance) SetTimeout(v *UpdateModelConnectionRequestBodyGovernanceTimeout) *UpdateModelConnectionRequestBodyGovernance {
	s.Timeout = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernance) Validate() error {
	if s.Fallback != nil {
		if err := s.Fallback.Validate(); err != nil {
			return err
		}
	}
	if s.Retry != nil {
		if err := s.Retry.Validate(); err != nil {
			return err
		}
	}
	if s.Timeout != nil {
		if err := s.Timeout.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernanceFallback struct {
	// The fallback parameters. When provided, the parameters completely replace the existing ones. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *UpdateModelConnectionRequestBodyGovernanceFallbackConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether the fallback policy is enabled. If disabled, the parameters are retained. If enabled and the target is empty, the fallback is not executed.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceFallback) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceFallback) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallback) GetConfig() *UpdateModelConnectionRequestBodyGovernanceFallbackConfig {
	return s.Config
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallback) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallback) SetConfig(v *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) *UpdateModelConnectionRequestBodyGovernanceFallback {
	s.Config = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallback) SetEnabled(v bool) *UpdateModelConnectionRequestBodyGovernanceFallback {
	s.Enabled = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallback) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernanceFallbackConfig struct {
	// The fallback target. A value of null clears the target but retains the switch status.
	//
	// if can be null:
	// true
	Target *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
	// The trigger scope. UPSTREAM_ONLY indicates upstream errors only. GATEWAY_AND_UPSTREAM indicates both gateway and upstream errors.
	//
	// example:
	//
	// UPSTREAM_ONLY
	TriggerScope *string `json:"triggerScope,omitempty" xml:"triggerScope,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceFallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceFallbackConfig) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) GetTarget() *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	return s.Target
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) GetTriggerScope() *string {
	return s.TriggerScope
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) SetTarget(v *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) *UpdateModelConnectionRequestBodyGovernanceFallbackConfig {
	s.Target = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) SetTriggerScope(v string) *UpdateModelConnectionRequestBodyGovernanceFallbackConfig {
	s.TriggerScope = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfig) Validate() error {
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget struct {
	// The ID of the fallback connection in the same workspace.
	//
	// example:
	//
	// mc-2
	ConnectionId *string `json:"connectionId,omitempty" xml:"connectionId,omitempty"`
	// The model ID in the fallback connection.
	//
	// example:
	//
	// model-1
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GetModelId() *string {
	return s.ModelId
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) SetConnectionId(v string) *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	s.ConnectionId = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) SetModelId(v string) *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	s.ModelId = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceFallbackConfigTarget) Validate() error {
	return dara.Validate(s)
}

type UpdateModelConnectionRequestBodyGovernanceRetry struct {
	// The basic retry parameters. When provided, the parameters completely replace the existing ones. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *UpdateModelConnectionRequestBodyGovernanceRetryConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether the timeout policy is enabled. If this parameter is missing, the original value is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceRetry) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceRetry) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetry) GetConfig() *UpdateModelConnectionRequestBodyGovernanceRetryConfig {
	return s.Config
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetry) SetConfig(v *UpdateModelConnectionRequestBodyGovernanceRetryConfig) *UpdateModelConnectionRequestBodyGovernanceRetry {
	s.Config = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetry) SetEnabled(v bool) *UpdateModelConnectionRequestBodyGovernanceRetry {
	s.Enabled = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetry) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernanceRetryConfig struct {
	// The maximum number of retries. Valid values: 1 to 10. This number does not include the initial call.
	//
	// example:
	//
	// 2
	MaxRetries *int32 `json:"maxRetries,omitempty" xml:"maxRetries,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceRetryConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceRetryConfig) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetryConfig) GetMaxRetries() *int32 {
	return s.MaxRetries
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetryConfig) SetMaxRetries(v int32) *UpdateModelConnectionRequestBodyGovernanceRetryConfig {
	s.MaxRetries = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceRetryConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateModelConnectionRequestBodyGovernanceTimeout struct {
	// The request timeout parameters. When provided, the parameters completely replace the existing ones. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether the timeout policy is enabled. If this parameter is missing, the original value is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceTimeout) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceTimeout) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeout) GetConfig() *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig {
	return s.Config
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeout) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeout) SetConfig(v *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) *UpdateModelConnectionRequestBodyGovernanceTimeout {
	s.Config = v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeout) SetEnabled(v bool) *UpdateModelConnectionRequestBodyGovernanceTimeout {
	s.Enabled = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeout) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateModelConnectionRequestBodyGovernanceTimeoutConfig struct {
	// The timeout period in seconds. The value must be a non-negative integer. A value of 0 indicates no limit.
	//
	// example:
	//
	// 60
	Seconds *int32 `json:"seconds,omitempty" xml:"seconds,omitempty"`
}

func (s UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) GoString() string {
	return s.String()
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) GetSeconds() *int32 {
	return s.Seconds
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) SetSeconds(v int32) *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig {
	s.Seconds = &v
	return s
}

func (s *UpdateModelConnectionRequestBodyGovernanceTimeoutConfig) Validate() error {
	return dara.Validate(s)
}
