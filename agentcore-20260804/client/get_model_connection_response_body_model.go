// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetModelConnectionResponseBody
	GetCode() *string
	SetData(v *GetModelConnectionResponseBodyData) *GetModelConnectionResponseBody
	GetData() *GetModelConnectionResponseBodyData
	SetHttpStatusCode(v int32) *GetModelConnectionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetModelConnectionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetModelConnectionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetModelConnectionResponseBody
	GetSuccess() *bool
}

type GetModelConnectionResponseBody struct {
	// The business status code. A value of SUCCESS indicates success.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The detailed information about the model connection.
	Data *GetModelConnectionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The request processing result message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-1
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request succeeded.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetModelConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetModelConnectionResponseBody) GetData() *GetModelConnectionResponseBodyData {
	return s.Data
}

func (s *GetModelConnectionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetModelConnectionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetModelConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetModelConnectionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetModelConnectionResponseBody) SetCode(v string) *GetModelConnectionResponseBody {
	s.Code = &v
	return s
}

func (s *GetModelConnectionResponseBody) SetData(v *GetModelConnectionResponseBodyData) *GetModelConnectionResponseBody {
	s.Data = v
	return s
}

func (s *GetModelConnectionResponseBody) SetHttpStatusCode(v int32) *GetModelConnectionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetModelConnectionResponseBody) SetMessage(v string) *GetModelConnectionResponseBody {
	s.Message = &v
	return s
}

func (s *GetModelConnectionResponseBody) SetRequestId(v string) *GetModelConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetModelConnectionResponseBody) SetSuccess(v bool) *GetModelConnectionResponseBody {
	s.Success = &v
	return s
}

func (s *GetModelConnectionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyData struct {
	// The number of API keys configured in the model connection.
	//
	// example:
	//
	// 1
	ApiKeyCount *int32 `json:"apiKeyCount,omitempty" xml:"apiKeyCount,omitempty"`
	// The list of API keys used to access the upstream model service. The list must contain at least one non-empty value.
	ApiKeys []*string `json:"apiKeys,omitempty" xml:"apiKeys,omitempty" type:"Repeated"`
	// The model connection ID.
	//
	// example:
	//
	// mc-1
	ConnectionId *string `json:"connectionId,omitempty" xml:"connectionId,omitempty"`
	// The time when the resource was created. The time follows the RFC 3339 UTC format.
	//
	// example:
	//
	// 2026-08-09T00:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Indicates whether access credentials are configured for the model connection.
	CredentialConfigured *bool `json:"credentialConfigured,omitempty" xml:"credentialConfigured,omitempty"`
	// The description of the model connection. The description can be up to 255 characters in length.
	//
	// example:
	//
	// description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The absolute HTTP or HTTPS URL of the upstream model service. The URL can be up to 1,024 characters in length.
	//
	// example:
	//
	// https://dashscope.aliyuncs.com/compatible-mode/v1
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The current governance configuration saved for the model connection, including rate limiting, request timeout, basic retry, and fallback model policies.
	Governance *GetModelConnectionResponseBodyDataGovernance `json:"governance,omitempty" xml:"governance,omitempty" type:"Struct"`
	// The name of the model connection. The name must be 1 to 128 non-whitespace characters in length.
	//
	// example:
	//
	// name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The protocol to invoke the model. Currently, only OpenAI/v1 is supported. If Settings are not specified during model creation for the connection, this default value is used.
	//
	// example:
	//
	// OpenAI/v1
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The model provider type.
	//
	// example:
	//
	// qwen
	ProviderType *string `json:"providerType,omitempty" xml:"providerType,omitempty"`
	// The region ID of the resource.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The resource status.
	//
	// example:
	//
	// Active
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The failure summary returned when the model connection fails to be published or when deletion fails but the connection remains in the Deleting state. This field is empty for other states.
	//
	// example:
	//
	// GatewayOperationException
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The time when the resource was last updated. The time follows the RFC 3339 UTC format.
	//
	// example:
	//
	// 2026-08-09T00:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// ws-1
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetModelConnectionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyData) GetApiKeyCount() *int32 {
	return s.ApiKeyCount
}

func (s *GetModelConnectionResponseBodyData) GetApiKeys() []*string {
	return s.ApiKeys
}

func (s *GetModelConnectionResponseBodyData) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *GetModelConnectionResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetModelConnectionResponseBodyData) GetCredentialConfigured() *bool {
	return s.CredentialConfigured
}

func (s *GetModelConnectionResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetModelConnectionResponseBodyData) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetModelConnectionResponseBodyData) GetGovernance() *GetModelConnectionResponseBodyDataGovernance {
	return s.Governance
}

func (s *GetModelConnectionResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetModelConnectionResponseBodyData) GetProtocol() *string {
	return s.Protocol
}

func (s *GetModelConnectionResponseBodyData) GetProviderType() *string {
	return s.ProviderType
}

func (s *GetModelConnectionResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetModelConnectionResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetModelConnectionResponseBodyData) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetModelConnectionResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetModelConnectionResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetModelConnectionResponseBodyData) SetApiKeyCount(v int32) *GetModelConnectionResponseBodyData {
	s.ApiKeyCount = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetApiKeys(v []*string) *GetModelConnectionResponseBodyData {
	s.ApiKeys = v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetConnectionId(v string) *GetModelConnectionResponseBodyData {
	s.ConnectionId = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetCreatedAt(v string) *GetModelConnectionResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetCredentialConfigured(v bool) *GetModelConnectionResponseBodyData {
	s.CredentialConfigured = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetDescription(v string) *GetModelConnectionResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetEndpoint(v string) *GetModelConnectionResponseBodyData {
	s.Endpoint = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetGovernance(v *GetModelConnectionResponseBodyDataGovernance) *GetModelConnectionResponseBodyData {
	s.Governance = v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetName(v string) *GetModelConnectionResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetProtocol(v string) *GetModelConnectionResponseBodyData {
	s.Protocol = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetProviderType(v string) *GetModelConnectionResponseBodyData {
	s.ProviderType = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetRegionId(v string) *GetModelConnectionResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetStatus(v string) *GetModelConnectionResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetStatusReason(v string) *GetModelConnectionResponseBodyData {
	s.StatusReason = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetUpdatedAt(v string) *GetModelConnectionResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) SetWorkspaceId(v string) *GetModelConnectionResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetModelConnectionResponseBodyData) Validate() error {
	if s.Governance != nil {
		if err := s.Governance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyDataGovernance struct {
	// The fallback model configuration.
	Fallback *GetModelConnectionResponseBodyDataGovernanceFallback `json:"fallback,omitempty" xml:"fallback,omitempty" type:"Struct"`
	// The basic retry configuration.
	Retry *GetModelConnectionResponseBodyDataGovernanceRetry `json:"retry,omitempty" xml:"retry,omitempty" type:"Struct"`
	// The request timeout configuration.
	Timeout *GetModelConnectionResponseBodyDataGovernanceTimeout `json:"timeout,omitempty" xml:"timeout,omitempty" type:"Struct"`
}

func (s GetModelConnectionResponseBodyDataGovernance) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernance) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernance) GetFallback() *GetModelConnectionResponseBodyDataGovernanceFallback {
	return s.Fallback
}

func (s *GetModelConnectionResponseBodyDataGovernance) GetRetry() *GetModelConnectionResponseBodyDataGovernanceRetry {
	return s.Retry
}

func (s *GetModelConnectionResponseBodyDataGovernance) GetTimeout() *GetModelConnectionResponseBodyDataGovernanceTimeout {
	return s.Timeout
}

func (s *GetModelConnectionResponseBodyDataGovernance) SetFallback(v *GetModelConnectionResponseBodyDataGovernanceFallback) *GetModelConnectionResponseBodyDataGovernance {
	s.Fallback = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernance) SetRetry(v *GetModelConnectionResponseBodyDataGovernanceRetry) *GetModelConnectionResponseBodyDataGovernance {
	s.Retry = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernance) SetTimeout(v *GetModelConnectionResponseBodyDataGovernanceTimeout) *GetModelConnectionResponseBodyDataGovernance {
	s.Timeout = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernance) Validate() error {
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

type GetModelConnectionResponseBodyDataGovernanceFallback struct {
	// The fallback parameters. The entire configuration is replaced when this parameter is passed. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *GetModelConnectionResponseBodyDataGovernanceFallbackConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The switch. Parameters are retained when the feature is disabled. Fallback is not executed when the feature is enabled and the target is empty.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceFallback) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceFallback) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallback) GetConfig() *GetModelConnectionResponseBodyDataGovernanceFallbackConfig {
	return s.Config
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallback) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallback) SetConfig(v *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) *GetModelConnectionResponseBodyDataGovernanceFallback {
	s.Config = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallback) SetEnabled(v bool) *GetModelConnectionResponseBodyDataGovernanceFallback {
	s.Enabled = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallback) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyDataGovernanceFallbackConfig struct {
	// The fallback target. A value of null clears the target but retains the switch.
	//
	// if can be null:
	// true
	Target *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget `json:"target,omitempty" xml:"target,omitempty" type:"Struct"`
	// The trigger scope. Valid values: UPSTREAM_ONLY for upstream errors only, and GATEWAY_AND_UPSTREAM for both gateway and upstream errors.
	//
	// example:
	//
	// UPSTREAM_ONLY
	TriggerScope *string `json:"triggerScope,omitempty" xml:"triggerScope,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceFallbackConfig) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceFallbackConfig) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) GetTarget() *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget {
	return s.Target
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) GetTriggerScope() *string {
	return s.TriggerScope
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) SetTarget(v *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) *GetModelConnectionResponseBodyDataGovernanceFallbackConfig {
	s.Target = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) SetTriggerScope(v string) *GetModelConnectionResponseBodyDataGovernanceFallbackConfig {
	s.TriggerScope = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfig) Validate() error {
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget struct {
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

func (s GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) GetModelId() *string {
	return s.ModelId
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) SetConnectionId(v string) *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget {
	s.ConnectionId = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) SetModelId(v string) *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget {
	s.ModelId = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceFallbackConfigTarget) Validate() error {
	return dara.Validate(s)
}

type GetModelConnectionResponseBodyDataGovernanceRetry struct {
	// The basic retry parameters. The entire configuration is replaced when this parameter is passed. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *GetModelConnectionResponseBodyDataGovernanceRetryConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The switch. The original value is retained if this parameter is missing.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceRetry) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceRetry) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetry) GetConfig() *GetModelConnectionResponseBodyDataGovernanceRetryConfig {
	return s.Config
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetry) SetConfig(v *GetModelConnectionResponseBodyDataGovernanceRetryConfig) *GetModelConnectionResponseBodyDataGovernanceRetry {
	s.Config = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetry) SetEnabled(v bool) *GetModelConnectionResponseBodyDataGovernanceRetry {
	s.Enabled = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetry) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyDataGovernanceRetryConfig struct {
	// The number of retries. Valid values: 1 to 10, excluding the initial call.
	//
	// example:
	//
	// 2
	MaxRetries *int32 `json:"maxRetries,omitempty" xml:"maxRetries,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceRetryConfig) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceRetryConfig) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetryConfig) GetMaxRetries() *int32 {
	return s.MaxRetries
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetryConfig) SetMaxRetries(v int32) *GetModelConnectionResponseBodyDataGovernanceRetryConfig {
	s.MaxRetries = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceRetryConfig) Validate() error {
	return dara.Validate(s)
}

type GetModelConnectionResponseBodyDataGovernanceTimeout struct {
	// The request timeout parameters. The entire configuration is replaced when this parameter is passed. Null values are not accepted.
	//
	// if can be null:
	// false
	Config *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig `json:"config,omitempty" xml:"config,omitempty" type:"Struct"`
	// The switch. The original value is retained if this parameter is missing.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceTimeout) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceTimeout) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeout) GetConfig() *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig {
	return s.Config
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeout) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeout) SetConfig(v *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) *GetModelConnectionResponseBodyDataGovernanceTimeout {
	s.Config = v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeout) SetEnabled(v bool) *GetModelConnectionResponseBodyDataGovernanceTimeout {
	s.Enabled = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeout) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetModelConnectionResponseBodyDataGovernanceTimeoutConfig struct {
	// The timeout period in seconds. The value must be a non-negative integer. A value of 0 indicates no limit for this item.
	//
	// example:
	//
	// 60
	Seconds *int32 `json:"seconds,omitempty" xml:"seconds,omitempty"`
}

func (s GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) String() string {
	return dara.Prettify(s)
}

func (s GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) GoString() string {
	return s.String()
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) GetSeconds() *int32 {
	return s.Seconds
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) SetSeconds(v int32) *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig {
	s.Seconds = &v
	return s
}

func (s *GetModelConnectionResponseBodyDataGovernanceTimeoutConfig) Validate() error {
	return dara.Validate(s)
}
