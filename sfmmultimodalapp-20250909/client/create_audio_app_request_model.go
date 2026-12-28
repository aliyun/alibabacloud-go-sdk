// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAudioAppRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppName(v string) *CreateAudioAppRequest
	GetAppName() *string
	SetModelConfig(v *CreateAudioAppRequestModelConfig) *CreateAudioAppRequest
	GetModelConfig() *CreateAudioAppRequestModelConfig
	SetPrompt(v string) *CreateAudioAppRequest
	GetPrompt() *string
	SetWorkspaceId(v string) *CreateAudioAppRequest
	GetWorkspaceId() *string
}

type CreateAudioAppRequest struct {
	AppName     *string                           `json:"AppName,omitempty" xml:"AppName,omitempty"`
	ModelConfig *CreateAudioAppRequestModelConfig `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty" type:"Struct"`
	Prompt      *string                           `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// example:
	//
	// llm-xxx
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateAudioAppRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequest) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequest) GetAppName() *string {
	return s.AppName
}

func (s *CreateAudioAppRequest) GetModelConfig() *CreateAudioAppRequestModelConfig {
	return s.ModelConfig
}

func (s *CreateAudioAppRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateAudioAppRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateAudioAppRequest) SetAppName(v string) *CreateAudioAppRequest {
	s.AppName = &v
	return s
}

func (s *CreateAudioAppRequest) SetModelConfig(v *CreateAudioAppRequestModelConfig) *CreateAudioAppRequest {
	s.ModelConfig = v
	return s
}

func (s *CreateAudioAppRequest) SetPrompt(v string) *CreateAudioAppRequest {
	s.Prompt = &v
	return s
}

func (s *CreateAudioAppRequest) SetWorkspaceId(v string) *CreateAudioAppRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateAudioAppRequest) Validate() error {
	if s.ModelConfig != nil {
		if err := s.ModelConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAudioAppRequestModelConfig struct {
	AudioModel          *string                                             `json:"AudioModel,omitempty" xml:"AudioModel,omitempty"`
	FunctionCalling     []*CreateAudioAppRequestModelConfigFunctionCalling  `json:"FunctionCalling,omitempty" xml:"FunctionCalling,omitempty" type:"Repeated"`
	HistoryLimit        *int32                                              `json:"HistoryLimit,omitempty" xml:"HistoryLimit,omitempty"`
	Language            *string                                             `json:"Language,omitempty" xml:"Language,omitempty"`
	McpServers          []*CreateAudioAppRequestModelConfigMcpServers       `json:"McpServers,omitempty" xml:"McpServers,omitempty" type:"Repeated"`
	OpenFunctionCalling *bool                                               `json:"OpenFunctionCalling,omitempty" xml:"OpenFunctionCalling,omitempty"`
	OpenMcp             *bool                                               `json:"OpenMcp,omitempty" xml:"OpenMcp,omitempty"`
	OpenWebSearch       *bool                                               `json:"OpenWebSearch,omitempty" xml:"OpenWebSearch,omitempty"`
	UserPromptParams    []*CreateAudioAppRequestModelConfigUserPromptParams `json:"UserPromptParams,omitempty" xml:"UserPromptParams,omitempty" type:"Repeated"`
}

func (s CreateAudioAppRequestModelConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfig) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfig) GetAudioModel() *string {
	return s.AudioModel
}

func (s *CreateAudioAppRequestModelConfig) GetFunctionCalling() []*CreateAudioAppRequestModelConfigFunctionCalling {
	return s.FunctionCalling
}

func (s *CreateAudioAppRequestModelConfig) GetHistoryLimit() *int32 {
	return s.HistoryLimit
}

func (s *CreateAudioAppRequestModelConfig) GetLanguage() *string {
	return s.Language
}

func (s *CreateAudioAppRequestModelConfig) GetMcpServers() []*CreateAudioAppRequestModelConfigMcpServers {
	return s.McpServers
}

func (s *CreateAudioAppRequestModelConfig) GetOpenFunctionCalling() *bool {
	return s.OpenFunctionCalling
}

func (s *CreateAudioAppRequestModelConfig) GetOpenMcp() *bool {
	return s.OpenMcp
}

func (s *CreateAudioAppRequestModelConfig) GetOpenWebSearch() *bool {
	return s.OpenWebSearch
}

func (s *CreateAudioAppRequestModelConfig) GetUserPromptParams() []*CreateAudioAppRequestModelConfigUserPromptParams {
	return s.UserPromptParams
}

func (s *CreateAudioAppRequestModelConfig) SetAudioModel(v string) *CreateAudioAppRequestModelConfig {
	s.AudioModel = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetFunctionCalling(v []*CreateAudioAppRequestModelConfigFunctionCalling) *CreateAudioAppRequestModelConfig {
	s.FunctionCalling = v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetHistoryLimit(v int32) *CreateAudioAppRequestModelConfig {
	s.HistoryLimit = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetLanguage(v string) *CreateAudioAppRequestModelConfig {
	s.Language = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetMcpServers(v []*CreateAudioAppRequestModelConfigMcpServers) *CreateAudioAppRequestModelConfig {
	s.McpServers = v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetOpenFunctionCalling(v bool) *CreateAudioAppRequestModelConfig {
	s.OpenFunctionCalling = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetOpenMcp(v bool) *CreateAudioAppRequestModelConfig {
	s.OpenMcp = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetOpenWebSearch(v bool) *CreateAudioAppRequestModelConfig {
	s.OpenWebSearch = &v
	return s
}

func (s *CreateAudioAppRequestModelConfig) SetUserPromptParams(v []*CreateAudioAppRequestModelConfigUserPromptParams) *CreateAudioAppRequestModelConfig {
	s.UserPromptParams = v
	return s
}

func (s *CreateAudioAppRequestModelConfig) Validate() error {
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

type CreateAudioAppRequestModelConfigFunctionCalling struct {
	Function *CreateAudioAppRequestModelConfigFunctionCallingFunction `json:"Function,omitempty" xml:"Function,omitempty" type:"Struct"`
}

func (s CreateAudioAppRequestModelConfigFunctionCalling) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfigFunctionCalling) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfigFunctionCalling) GetFunction() *CreateAudioAppRequestModelConfigFunctionCallingFunction {
	return s.Function
}

func (s *CreateAudioAppRequestModelConfigFunctionCalling) SetFunction(v *CreateAudioAppRequestModelConfigFunctionCallingFunction) *CreateAudioAppRequestModelConfigFunctionCalling {
	s.Function = v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCalling) Validate() error {
	if s.Function != nil {
		if err := s.Function.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAudioAppRequestModelConfigFunctionCallingFunction struct {
	Description *string                                                            `json:"Description,omitempty" xml:"Description,omitempty"`
	Name        *string                                                            `json:"Name,omitempty" xml:"Name,omitempty"`
	Parameters  *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
}

func (s CreateAudioAppRequestModelConfigFunctionCallingFunction) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfigFunctionCallingFunction) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) GetDescription() *string {
	return s.Description
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) GetName() *string {
	return s.Name
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) GetParameters() *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters {
	return s.Parameters
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) SetDescription(v string) *CreateAudioAppRequestModelConfigFunctionCallingFunction {
	s.Description = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) SetName(v string) *CreateAudioAppRequestModelConfigFunctionCallingFunction {
	s.Name = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) SetParameters(v *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) *CreateAudioAppRequestModelConfigFunctionCallingFunction {
	s.Parameters = v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunction) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters struct {
	Properties map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue `json:"Properties,omitempty" xml:"Properties,omitempty"`
	Required   []*string                                                               `json:"Required,omitempty" xml:"Required,omitempty" type:"Repeated"`
}

func (s CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) GetProperties() map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue {
	return s.Properties
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) GetRequired() []*string {
	return s.Required
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) SetProperties(v map[string]*ModelConfigFunctionCallingFunctionParametersPropertiesValue) *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters {
	s.Properties = v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) SetRequired(v []*string) *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters {
	s.Required = v
	return s
}

func (s *CreateAudioAppRequestModelConfigFunctionCallingFunctionParameters) Validate() error {
	return dara.Validate(s)
}

type CreateAudioAppRequestModelConfigMcpServers struct {
	AllowedTools  []*string          `json:"AllowedTools,omitempty" xml:"AllowedTools,omitempty" type:"Repeated"`
	Authorization *string            `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	Headers       map[string]*string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	ServerLabel   *string            `json:"ServerLabel,omitempty" xml:"ServerLabel,omitempty"`
	ServerUrl     *string            `json:"ServerUrl,omitempty" xml:"ServerUrl,omitempty"`
}

func (s CreateAudioAppRequestModelConfigMcpServers) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfigMcpServers) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfigMcpServers) GetAllowedTools() []*string {
	return s.AllowedTools
}

func (s *CreateAudioAppRequestModelConfigMcpServers) GetAuthorization() *string {
	return s.Authorization
}

func (s *CreateAudioAppRequestModelConfigMcpServers) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAudioAppRequestModelConfigMcpServers) GetServerLabel() *string {
	return s.ServerLabel
}

func (s *CreateAudioAppRequestModelConfigMcpServers) GetServerUrl() *string {
	return s.ServerUrl
}

func (s *CreateAudioAppRequestModelConfigMcpServers) SetAllowedTools(v []*string) *CreateAudioAppRequestModelConfigMcpServers {
	s.AllowedTools = v
	return s
}

func (s *CreateAudioAppRequestModelConfigMcpServers) SetAuthorization(v string) *CreateAudioAppRequestModelConfigMcpServers {
	s.Authorization = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigMcpServers) SetHeaders(v map[string]*string) *CreateAudioAppRequestModelConfigMcpServers {
	s.Headers = v
	return s
}

func (s *CreateAudioAppRequestModelConfigMcpServers) SetServerLabel(v string) *CreateAudioAppRequestModelConfigMcpServers {
	s.ServerLabel = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigMcpServers) SetServerUrl(v string) *CreateAudioAppRequestModelConfigMcpServers {
	s.ServerUrl = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigMcpServers) Validate() error {
	return dara.Validate(s)
}

type CreateAudioAppRequestModelConfigUserPromptParams struct {
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	Description  *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Type         *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateAudioAppRequestModelConfigUserPromptParams) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppRequestModelConfigUserPromptParams) GoString() string {
	return s.String()
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) GetDescription() *string {
	return s.Description
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) GetName() *string {
	return s.Name
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) GetType() *string {
	return s.Type
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) SetDefaultValue(v string) *CreateAudioAppRequestModelConfigUserPromptParams {
	s.DefaultValue = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) SetDescription(v string) *CreateAudioAppRequestModelConfigUserPromptParams {
	s.Description = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) SetName(v string) *CreateAudioAppRequestModelConfigUserPromptParams {
	s.Name = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) SetType(v string) *CreateAudioAppRequestModelConfigUserPromptParams {
	s.Type = &v
	return s
}

func (s *CreateAudioAppRequestModelConfigUserPromptParams) Validate() error {
	return dara.Validate(s)
}
