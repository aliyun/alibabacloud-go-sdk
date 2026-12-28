// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAudioAppAndBindingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *UpdateAudioAppAndBindingRequest
	GetAppId() *string
	SetAppName(v string) *UpdateAudioAppAndBindingRequest
	GetAppName() *string
	SetModelConfig(v *UpdateAudioAppAndBindingRequestModelConfig) *UpdateAudioAppAndBindingRequest
	GetModelConfig() *UpdateAudioAppAndBindingRequestModelConfig
	SetPrompt(v string) *UpdateAudioAppAndBindingRequest
	GetPrompt() *string
	SetWorkspaceId(v string) *UpdateAudioAppAndBindingRequest
	GetWorkspaceId() *string
}

type UpdateAudioAppAndBindingRequest struct {
	AppId       *string                                     `json:"AppId,omitempty" xml:"AppId,omitempty"`
	AppName     *string                                     `json:"AppName,omitempty" xml:"AppName,omitempty"`
	ModelConfig *UpdateAudioAppAndBindingRequestModelConfig `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty" type:"Struct"`
	Prompt      *string                                     `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	WorkspaceId *string                                     `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateAudioAppAndBindingRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequest) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequest) GetAppId() *string {
	return s.AppId
}

func (s *UpdateAudioAppAndBindingRequest) GetAppName() *string {
	return s.AppName
}

func (s *UpdateAudioAppAndBindingRequest) GetModelConfig() *UpdateAudioAppAndBindingRequestModelConfig {
	return s.ModelConfig
}

func (s *UpdateAudioAppAndBindingRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateAudioAppAndBindingRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateAudioAppAndBindingRequest) SetAppId(v string) *UpdateAudioAppAndBindingRequest {
	s.AppId = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequest) SetAppName(v string) *UpdateAudioAppAndBindingRequest {
	s.AppName = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequest) SetModelConfig(v *UpdateAudioAppAndBindingRequestModelConfig) *UpdateAudioAppAndBindingRequest {
	s.ModelConfig = v
	return s
}

func (s *UpdateAudioAppAndBindingRequest) SetPrompt(v string) *UpdateAudioAppAndBindingRequest {
	s.Prompt = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequest) SetWorkspaceId(v string) *UpdateAudioAppAndBindingRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequest) Validate() error {
	if s.ModelConfig != nil {
		if err := s.ModelConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAudioAppAndBindingRequestModelConfig struct {
	AudioModel          *string                                                       `json:"AudioModel,omitempty" xml:"AudioModel,omitempty"`
	FunctionCalling     []*UpdateAudioAppAndBindingRequestModelConfigFunctionCalling  `json:"FunctionCalling,omitempty" xml:"FunctionCalling,omitempty" type:"Repeated"`
	HistoryLimit        *int32                                                        `json:"HistoryLimit,omitempty" xml:"HistoryLimit,omitempty"`
	Language            *string                                                       `json:"Language,omitempty" xml:"Language,omitempty"`
	McpServers          []*UpdateAudioAppAndBindingRequestModelConfigMcpServers       `json:"McpServers,omitempty" xml:"McpServers,omitempty" type:"Repeated"`
	OpenFunctionCalling *bool                                                         `json:"OpenFunctionCalling,omitempty" xml:"OpenFunctionCalling,omitempty"`
	OpenMcp             *bool                                                         `json:"OpenMcp,omitempty" xml:"OpenMcp,omitempty"`
	OpenWebSearch       *bool                                                         `json:"OpenWebSearch,omitempty" xml:"OpenWebSearch,omitempty"`
	UserPromptParams    []*UpdateAudioAppAndBindingRequestModelConfigUserPromptParams `json:"UserPromptParams,omitempty" xml:"UserPromptParams,omitempty" type:"Repeated"`
}

func (s UpdateAudioAppAndBindingRequestModelConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfig) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetAudioModel() *string {
	return s.AudioModel
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetFunctionCalling() []*UpdateAudioAppAndBindingRequestModelConfigFunctionCalling {
	return s.FunctionCalling
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetHistoryLimit() *int32 {
	return s.HistoryLimit
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetLanguage() *string {
	return s.Language
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetMcpServers() []*UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	return s.McpServers
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetOpenFunctionCalling() *bool {
	return s.OpenFunctionCalling
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetOpenMcp() *bool {
	return s.OpenMcp
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetOpenWebSearch() *bool {
	return s.OpenWebSearch
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) GetUserPromptParams() []*UpdateAudioAppAndBindingRequestModelConfigUserPromptParams {
	return s.UserPromptParams
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetAudioModel(v string) *UpdateAudioAppAndBindingRequestModelConfig {
	s.AudioModel = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetFunctionCalling(v []*UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) *UpdateAudioAppAndBindingRequestModelConfig {
	s.FunctionCalling = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetHistoryLimit(v int32) *UpdateAudioAppAndBindingRequestModelConfig {
	s.HistoryLimit = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetLanguage(v string) *UpdateAudioAppAndBindingRequestModelConfig {
	s.Language = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetMcpServers(v []*UpdateAudioAppAndBindingRequestModelConfigMcpServers) *UpdateAudioAppAndBindingRequestModelConfig {
	s.McpServers = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetOpenFunctionCalling(v bool) *UpdateAudioAppAndBindingRequestModelConfig {
	s.OpenFunctionCalling = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetOpenMcp(v bool) *UpdateAudioAppAndBindingRequestModelConfig {
	s.OpenMcp = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetOpenWebSearch(v bool) *UpdateAudioAppAndBindingRequestModelConfig {
	s.OpenWebSearch = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) SetUserPromptParams(v []*UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) *UpdateAudioAppAndBindingRequestModelConfig {
	s.UserPromptParams = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfig) Validate() error {
	if s.FunctionCalling != nil {
		for _, item := range s.FunctionCalling {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.McpServers != nil {
		for _, item := range s.McpServers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UserPromptParams != nil {
		for _, item := range s.UserPromptParams {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateAudioAppAndBindingRequestModelConfigFunctionCalling struct {
	Function *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction `json:"Function,omitempty" xml:"Function,omitempty" type:"Struct"`
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) GetFunction() *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction {
	return s.Function
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) SetFunction(v *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) *UpdateAudioAppAndBindingRequestModelConfigFunctionCalling {
	s.Function = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCalling) Validate() error {
	if s.Function != nil {
		if err := s.Function.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction struct {
	Description *string                                                                      `json:"Description,omitempty" xml:"Description,omitempty"`
	Name        *string                                                                      `json:"Name,omitempty" xml:"Name,omitempty"`
	Parameters  *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) GetDescription() *string {
	return s.Description
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) GetName() *string {
	return s.Name
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) GetParameters() *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters {
	return s.Parameters
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) SetDescription(v string) *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction {
	s.Description = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) SetName(v string) *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction {
	s.Name = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) SetParameters(v *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction {
	s.Parameters = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunction) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters struct {
	Properties map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue `json:"Properties,omitempty" xml:"Properties,omitempty"`
	Required   []*string                                                               `json:"Required,omitempty" xml:"Required,omitempty" type:"Repeated"`
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) GetProperties() map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue {
	return s.Properties
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) GetRequired() []*string {
	return s.Required
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) SetProperties(v map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue) *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters {
	s.Properties = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) SetRequired(v []*string) *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters {
	s.Required = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigFunctionCallingFunctionParameters) Validate() error {
	return dara.Validate(s)
}

type UpdateAudioAppAndBindingRequestModelConfigMcpServers struct {
	AllowedTools  []*string          `json:"AllowedTools,omitempty" xml:"AllowedTools,omitempty" type:"Repeated"`
	Authorization *string            `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	Headers       map[string]*string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	ServerLabel   *string            `json:"ServerLabel,omitempty" xml:"ServerLabel,omitempty"`
	ServerUrl     *string            `json:"ServerUrl,omitempty" xml:"ServerUrl,omitempty"`
}

func (s UpdateAudioAppAndBindingRequestModelConfigMcpServers) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfigMcpServers) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) GetAllowedTools() []*string {
	return s.AllowedTools
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) GetAuthorization() *string {
	return s.Authorization
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) GetServerLabel() *string {
	return s.ServerLabel
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) GetServerUrl() *string {
	return s.ServerUrl
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) SetAllowedTools(v []*string) *UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	s.AllowedTools = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) SetAuthorization(v string) *UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	s.Authorization = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) SetHeaders(v map[string]*string) *UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	s.Headers = v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) SetServerLabel(v string) *UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	s.ServerLabel = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) SetServerUrl(v string) *UpdateAudioAppAndBindingRequestModelConfigMcpServers {
	s.ServerUrl = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigMcpServers) Validate() error {
	return dara.Validate(s)
}

type UpdateAudioAppAndBindingRequestModelConfigUserPromptParams struct {
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	Description  *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Type         *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) GetDescription() *string {
	return s.Description
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) GetName() *string {
	return s.Name
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) GetType() *string {
	return s.Type
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) SetDefaultValue(v string) *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams {
	s.DefaultValue = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) SetDescription(v string) *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams {
	s.Description = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) SetName(v string) *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams {
	s.Name = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) SetType(v string) *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams {
	s.Type = &v
	return s
}

func (s *UpdateAudioAppAndBindingRequestModelConfigUserPromptParams) Validate() error {
	return dara.Validate(s)
}
