// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateModelConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateModelConnectionRequestBody) *CreateModelConnectionRequest
	GetBody() *CreateModelConnectionRequestBody
	SetClientToken(v string) *CreateModelConnectionRequest
	GetClientToken() *string
}

type CreateModelConnectionRequest struct {
	// The request body.
	Body *CreateModelConnectionRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The client token used for idempotence. This parameter is not supported.
	//
	// example:
	//
	// client-token-1
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateModelConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequest) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequest) GetBody() *CreateModelConnectionRequestBody {
	return s.Body
}

func (s *CreateModelConnectionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateModelConnectionRequest) SetBody(v *CreateModelConnectionRequestBody) *CreateModelConnectionRequest {
	s.Body = v
	return s
}

func (s *CreateModelConnectionRequest) SetClientToken(v string) *CreateModelConnectionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateModelConnectionRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBody struct {
	// The list of API keys used to access the upstream model service. The list must contain at least one non-empty value.
	//
	// This parameter is required.
	ApiKeys []*string `json:"apiKeys,omitempty" xml:"apiKeys,omitempty" type:"Repeated"`
	// The description of the model connection. The description can be up to 255 characters in length.
	//
	// example:
	//
	// description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The absolute HTTP or HTTPS URL of the upstream model service. The URL can be up to 1,024 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://dashscope.aliyuncs.com/compatible-mode/v1
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The model governance configuration. You can configure throttling, request timeout, basic retry, and fallback model policies when you create a connection. Policies that are not provided are not enabled.
	//
	// if can be null:
	// false
	Governance *CreateModelConnectionRequestBodyGovernance `json:"governance,omitempty" xml:"governance,omitempty" type:"Struct"`
	// The name of the model connection. The name must be 1 to 128 non-whitespace characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The model invoke protocol. Currently, only OpenAI/v1 is supported. If the Settings are not specified during model creation, this default value is used.
	//
	// example:
	//
	// OpenAI/v1
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The model provider type. Predefined providers can be queried by calling [ListPredefinedModelProviders](https://api.aliyun.com/document/AgentCore/2026-08-04/ListPredefinedModelProviders). The custom, anthropic, and gemini types are also supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// qwen
	ProviderType *string `json:"providerType,omitempty" xml:"providerType,omitempty"`
}

func (s CreateModelConnectionRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBody) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBody) GetApiKeys() []*string {
	return s.ApiKeys
}

func (s *CreateModelConnectionRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateModelConnectionRequestBody) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateModelConnectionRequestBody) GetGovernance() *CreateModelConnectionRequestBodyGovernance {
	return s.Governance
}

func (s *CreateModelConnectionRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateModelConnectionRequestBody) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateModelConnectionRequestBody) GetProviderType() *string {
	return s.ProviderType
}

func (s *CreateModelConnectionRequestBody) SetApiKeys(v []*string) *CreateModelConnectionRequestBody {
	s.ApiKeys = v
	return s
}

func (s *CreateModelConnectionRequestBody) SetDescription(v string) *CreateModelConnectionRequestBody {
	s.Description = &v
	return s
}

func (s *CreateModelConnectionRequestBody) SetEndpoint(v string) *CreateModelConnectionRequestBody {
	s.Endpoint = &v
	return s
}

func (s *CreateModelConnectionRequestBody) SetGovernance(v *CreateModelConnectionRequestBodyGovernance) *CreateModelConnectionRequestBody {
	s.Governance = v
	return s
}

func (s *CreateModelConnectionRequestBody) SetName(v string) *CreateModelConnectionRequestBody {
	s.Name = &v
	return s
}

func (s *CreateModelConnectionRequestBody) SetProtocol(v string) *CreateModelConnectionRequestBody {
	s.Protocol = &v
	return s
}

func (s *CreateModelConnectionRequestBody) SetProviderType(v string) *CreateModelConnectionRequestBody {
	s.ProviderType = &v
	return s
}

func (s *CreateModelConnectionRequestBody) Validate() error {
	if s.Governance != nil {
		if err := s.Governance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBodyGovernance struct {
	// The fallback model configuration.
	Fallback *CreateModelConnectionRequestBodyGovernanceFallback `json:"fallback,omitempty" xml:"fallback,omitempty" type:"Struct"`
	// The basic retry configuration.
	Retry *CreateModelConnectionRequestBodyGovernanceRetry `json:"retry,omitempty" xml:"retry,omitempty" type:"Struct"`
	// The request timeout configuration.
	Timeout *CreateModelConnectionRequestBodyGovernanceTimeout `json:"timeout,omitempty" xml:"timeout,omitempty" type:"Struct"`
}

func (s CreateModelConnectionRequestBodyGovernance) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernance) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernance) GetFallback() *CreateModelConnectionRequestBodyGovernanceFallback {
	return s.Fallback
}

func (s *CreateModelConnectionRequestBodyGovernance) GetRetry() *CreateModelConnectionRequestBodyGovernanceRetry {
	return s.Retry
}

func (s *CreateModelConnectionRequestBodyGovernance) GetTimeout() *CreateModelConnectionRequestBodyGovernanceTimeout {
	return s.Timeout
}

func (s *CreateModelConnectionRequestBodyGovernance) SetFallback(v *CreateModelConnectionRequestBodyGovernanceFallback) *CreateModelConnectionRequestBodyGovernance {
	s.Fallback = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernance) SetRetry(v *CreateModelConnectionRequestBodyGovernanceRetry) *CreateModelConnectionRequestBodyGovernance {
	s.Retry = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernance) SetTimeout(v *CreateModelConnectionRequestBodyGovernanceTimeout) *CreateModelConnectionRequestBodyGovernance {
	s.Timeout = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernance) Validate() error {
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

type CreateModelConnectionRequestBodyGovernanceFallback struct {
	// The fallback parameters. When this parameter is passed, the entire configuration is replaced. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *CreateModelConnectionRequestBodyGovernanceFallbackConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether to enable the feature. If the feature is disabled, the parameters are retained. If the feature is enabled and the target is empty, the fallback is not executed.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceFallback) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceFallback) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceFallback) GetConfig() *CreateModelConnectionRequestBodyGovernanceFallbackConfig {
	return s.Config
}

func (s *CreateModelConnectionRequestBodyGovernanceFallback) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateModelConnectionRequestBodyGovernanceFallback) SetConfig(v *CreateModelConnectionRequestBodyGovernanceFallbackConfig) *CreateModelConnectionRequestBodyGovernanceFallback {
	s.Config = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallback) SetEnabled(v bool) *CreateModelConnectionRequestBodyGovernanceFallback {
	s.Enabled = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallback) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBodyGovernanceFallbackConfig struct {
	// The fallback target. A value of null indicates that the target is cleared, but the switch is retained.
	//
	// if can be null:
	// true
	Target *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
	// The trigger scope. UPSTREAM_ONLY indicates upstream errors only. GATEWAY_AND_UPSTREAM indicates both gateway and upstream errors.
	//
	// example:
	//
	// UPSTREAM_ONLY
	TriggerScope *string `json:"triggerScope,omitempty" xml:"triggerScope,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceFallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceFallbackConfig) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfig) GetTarget() *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	return s.Target
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfig) GetTriggerScope() *string {
	return s.TriggerScope
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfig) SetTarget(v *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) *CreateModelConnectionRequestBodyGovernanceFallbackConfig {
	s.Target = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfig) SetTriggerScope(v string) *CreateModelConnectionRequestBodyGovernanceFallbackConfig {
	s.TriggerScope = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfig) Validate() error {
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget struct {
	// The ID of the fallback connection in the same workspace.
	//
	// example:
	//
	// mc-2
	ConnectionId *string `json:"connectionId,omitempty" xml:"connectionId,omitempty"`
	// The ID of the model in the fallback connection.
	//
	// example:
	//
	// model-1
	ModelId *string `json:"modelId,omitempty" xml:"modelId,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) GetModelId() *string {
	return s.ModelId
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) SetConnectionId(v string) *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	s.ConnectionId = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) SetModelId(v string) *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget {
	s.ModelId = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceFallbackConfigTarget) Validate() error {
	return dara.Validate(s)
}

type CreateModelConnectionRequestBodyGovernanceRetry struct {
	// The basic retry parameters. When this parameter is passed, the entire configuration is replaced. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *CreateModelConnectionRequestBodyGovernanceRetryConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether to enable the feature. If this parameter is missing, the original value is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceRetry) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceRetry) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceRetry) GetConfig() *CreateModelConnectionRequestBodyGovernanceRetryConfig {
	return s.Config
}

func (s *CreateModelConnectionRequestBodyGovernanceRetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateModelConnectionRequestBodyGovernanceRetry) SetConfig(v *CreateModelConnectionRequestBodyGovernanceRetryConfig) *CreateModelConnectionRequestBodyGovernanceRetry {
	s.Config = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceRetry) SetEnabled(v bool) *CreateModelConnectionRequestBodyGovernanceRetry {
	s.Enabled = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceRetry) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBodyGovernanceRetryConfig struct {
	// The maximum number of retries. Valid values: 1 to 10. This number does not include the initial call.
	//
	// example:
	//
	// 2
	MaxRetries *int32 `json:"maxRetries,omitempty" xml:"maxRetries,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceRetryConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceRetryConfig) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceRetryConfig) GetMaxRetries() *int32 {
	return s.MaxRetries
}

func (s *CreateModelConnectionRequestBodyGovernanceRetryConfig) SetMaxRetries(v int32) *CreateModelConnectionRequestBodyGovernanceRetryConfig {
	s.MaxRetries = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceRetryConfig) Validate() error {
	return dara.Validate(s)
}

type CreateModelConnectionRequestBodyGovernanceTimeout struct {
	// The request timeout parameters. When this parameter is passed, the entire configuration is replaced. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *CreateModelConnectionRequestBodyGovernanceTimeoutConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// Specifies whether to enable the feature. If this parameter is missing, the original value is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceTimeout) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceTimeout) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeout) GetConfig() *CreateModelConnectionRequestBodyGovernanceTimeoutConfig {
	return s.Config
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeout) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeout) SetConfig(v *CreateModelConnectionRequestBodyGovernanceTimeoutConfig) *CreateModelConnectionRequestBodyGovernanceTimeout {
	s.Config = v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeout) SetEnabled(v bool) *CreateModelConnectionRequestBodyGovernanceTimeout {
	s.Enabled = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeout) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateModelConnectionRequestBodyGovernanceTimeoutConfig struct {
	// The timeout period in seconds. The value must be a non-negative integer. A value of 0 indicates no limit.
	//
	// example:
	//
	// 60
	Seconds *int32 `json:"seconds,omitempty" xml:"seconds,omitempty"`
}

func (s CreateModelConnectionRequestBodyGovernanceTimeoutConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateModelConnectionRequestBodyGovernanceTimeoutConfig) GoString() string {
	return s.String()
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeoutConfig) GetSeconds() *int32 {
	return s.Seconds
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeoutConfig) SetSeconds(v int32) *CreateModelConnectionRequestBodyGovernanceTimeoutConfig {
	s.Seconds = &v
	return s
}

func (s *CreateModelConnectionRequestBodyGovernanceTimeoutConfig) Validate() error {
	return dara.Validate(s)
}
