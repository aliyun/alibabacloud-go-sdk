// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMmAppResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppInfoList(v []*ListMmAppResponseBodyAppInfoList) *ListMmAppResponseBody
	GetAppInfoList() []*ListMmAppResponseBodyAppInfoList
	SetPageNumber(v int32) *ListMmAppResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListMmAppResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListMmAppResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListMmAppResponseBody
	GetTotalCount() *int32
}

type ListMmAppResponseBody struct {
	AppInfoList []*ListMmAppResponseBodyAppInfoList `json:"AppInfoList,omitempty" xml:"AppInfoList,omitempty" type:"Repeated"`
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// example:
	//
	// xxxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListMmAppResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBody) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBody) GetAppInfoList() []*ListMmAppResponseBodyAppInfoList {
	return s.AppInfoList
}

func (s *ListMmAppResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListMmAppResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListMmAppResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMmAppResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListMmAppResponseBody) SetAppInfoList(v []*ListMmAppResponseBodyAppInfoList) *ListMmAppResponseBody {
	s.AppInfoList = v
	return s
}

func (s *ListMmAppResponseBody) SetPageNumber(v int32) *ListMmAppResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListMmAppResponseBody) SetPageSize(v int32) *ListMmAppResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListMmAppResponseBody) SetRequestId(v string) *ListMmAppResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMmAppResponseBody) SetTotalCount(v int32) *ListMmAppResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMmAppResponseBody) Validate() error {
	if s.AppInfoList != nil {
		for _, item := range s.AppInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMmAppResponseBodyAppInfoList struct {
	// example:
	//
	// mm_xxxx
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// example:
	//
	// 多模态
	AppName            *string                                             `json:"AppName,omitempty" xml:"AppName,omitempty"`
	ConversationConfig *ListMmAppResponseBodyAppInfoListConversationConfig `json:"ConversationConfig,omitempty" xml:"ConversationConfig,omitempty" type:"Struct"`
	// example:
	//
	// 454564
	CreateUserId *string `json:"CreateUserId,omitempty" xml:"CreateUserId,omitempty"`
	// example:
	//
	// xxx
	CreateUserName *string `json:"CreateUserName,omitempty" xml:"CreateUserName,omitempty"`
	// example:
	//
	// xxx
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// example:
	//
	// xxx
	GmtModified *string                                      `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	ModelConfig *ListMmAppResponseBodyAppInfoListModelConfig `json:"ModelConfig,omitempty" xml:"ModelConfig,omitempty" type:"Struct"`
	// example:
	//
	// 56445
	ModifyUserId *string `json:"ModifyUserId,omitempty" xml:"ModifyUserId,omitempty"`
	// example:
	//
	// xxx
	ModifyUserName *string `json:"ModifyUserName,omitempty" xml:"ModifyUserName,omitempty"`
	// example:
	//
	// 提示词
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// example:
	//
	// 1
	PublishVersion *int64 `json:"PublishVersion,omitempty" xml:"PublishVersion,omitempty"`
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoList) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoList) GetAppId() *string {
	return s.AppId
}

func (s *ListMmAppResponseBodyAppInfoList) GetAppName() *string {
	return s.AppName
}

func (s *ListMmAppResponseBodyAppInfoList) GetConversationConfig() *ListMmAppResponseBodyAppInfoListConversationConfig {
	return s.ConversationConfig
}

func (s *ListMmAppResponseBodyAppInfoList) GetCreateUserId() *string {
	return s.CreateUserId
}

func (s *ListMmAppResponseBodyAppInfoList) GetCreateUserName() *string {
	return s.CreateUserName
}

func (s *ListMmAppResponseBodyAppInfoList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListMmAppResponseBodyAppInfoList) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListMmAppResponseBodyAppInfoList) GetModelConfig() *ListMmAppResponseBodyAppInfoListModelConfig {
	return s.ModelConfig
}

func (s *ListMmAppResponseBodyAppInfoList) GetModifyUserId() *string {
	return s.ModifyUserId
}

func (s *ListMmAppResponseBodyAppInfoList) GetModifyUserName() *string {
	return s.ModifyUserName
}

func (s *ListMmAppResponseBodyAppInfoList) GetPrompt() *string {
	return s.Prompt
}

func (s *ListMmAppResponseBodyAppInfoList) GetPublishVersion() *int64 {
	return s.PublishVersion
}

func (s *ListMmAppResponseBodyAppInfoList) GetStatus() *int32 {
	return s.Status
}

func (s *ListMmAppResponseBodyAppInfoList) SetAppId(v string) *ListMmAppResponseBodyAppInfoList {
	s.AppId = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetAppName(v string) *ListMmAppResponseBodyAppInfoList {
	s.AppName = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetConversationConfig(v *ListMmAppResponseBodyAppInfoListConversationConfig) *ListMmAppResponseBodyAppInfoList {
	s.ConversationConfig = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetCreateUserId(v string) *ListMmAppResponseBodyAppInfoList {
	s.CreateUserId = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetCreateUserName(v string) *ListMmAppResponseBodyAppInfoList {
	s.CreateUserName = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetGmtCreate(v string) *ListMmAppResponseBodyAppInfoList {
	s.GmtCreate = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetGmtModified(v string) *ListMmAppResponseBodyAppInfoList {
	s.GmtModified = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetModelConfig(v *ListMmAppResponseBodyAppInfoListModelConfig) *ListMmAppResponseBodyAppInfoList {
	s.ModelConfig = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetModifyUserId(v string) *ListMmAppResponseBodyAppInfoList {
	s.ModifyUserId = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetModifyUserName(v string) *ListMmAppResponseBodyAppInfoList {
	s.ModifyUserName = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetPrompt(v string) *ListMmAppResponseBodyAppInfoList {
	s.Prompt = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetPublishVersion(v int64) *ListMmAppResponseBodyAppInfoList {
	s.PublishVersion = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) SetStatus(v int32) *ListMmAppResponseBodyAppInfoList {
	s.Status = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoList) Validate() error {
	if s.ConversationConfig != nil {
		if err := s.ConversationConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ModelConfig != nil {
		if err := s.ModelConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMmAppResponseBodyAppInfoListConversationConfig struct {
	// example:
	//
	// xxx
	AsrModel *string `json:"AsrModel,omitempty" xml:"AsrModel,omitempty"`
	OpenAsr  *bool   `json:"OpenAsr,omitempty" xml:"OpenAsr,omitempty"`
	OpenTts  *bool   `json:"OpenTts,omitempty" xml:"OpenTts,omitempty"`
	// example:
	//
	// xxx
	TtsModel *string `json:"TtsModel,omitempty" xml:"TtsModel,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListConversationConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListConversationConfig) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) GetAsrModel() *string {
	return s.AsrModel
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) GetOpenAsr() *bool {
	return s.OpenAsr
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) GetOpenTts() *bool {
	return s.OpenTts
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) GetTtsModel() *string {
	return s.TtsModel
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) SetAsrModel(v string) *ListMmAppResponseBodyAppInfoListConversationConfig {
	s.AsrModel = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) SetOpenAsr(v bool) *ListMmAppResponseBodyAppInfoListConversationConfig {
	s.OpenAsr = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) SetOpenTts(v bool) *ListMmAppResponseBodyAppInfoListConversationConfig {
	s.OpenTts = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) SetTtsModel(v string) *ListMmAppResponseBodyAppInfoListConversationConfig {
	s.TtsModel = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListConversationConfig) Validate() error {
	return dara.Validate(s)
}

type ListMmAppResponseBodyAppInfoListModelConfig struct {
	AudioModel            *string                                                       `json:"AudioModel,omitempty" xml:"AudioModel,omitempty"`
	EnableIntentRecognize *bool                                                         `json:"EnableIntentRecognize,omitempty" xml:"EnableIntentRecognize,omitempty"`
	EnableTransition      *bool                                                         `json:"EnableTransition,omitempty" xml:"EnableTransition,omitempty"`
	FunctionCalling       []*ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling `json:"FunctionCalling,omitempty" xml:"FunctionCalling,omitempty" type:"Repeated"`
	// example:
	//
	// 5
	HistoryLimit     *string                                                  `json:"HistoryLimit,omitempty" xml:"HistoryLimit,omitempty"`
	IntentOnlySwitch *bool                                                    `json:"IntentOnlySwitch,omitempty" xml:"IntentOnlySwitch,omitempty"`
	Language         *string                                                  `json:"Language,omitempty" xml:"Language,omitempty"`
	McpServers       []*ListMmAppResponseBodyAppInfoListModelConfigMcpServers `json:"McpServers,omitempty" xml:"McpServers,omitempty" type:"Repeated"`
	// example:
	//
	// MMH
	ModelType           *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	OpenFunctionCalling *bool   `json:"OpenFunctionCalling,omitempty" xml:"OpenFunctionCalling,omitempty"`
	OpenMcp             *bool   `json:"OpenMcp,omitempty" xml:"OpenMcp,omitempty"`
	OpenMemory          *bool   `json:"OpenMemory,omitempty" xml:"OpenMemory,omitempty"`
	OpenWebSearch       *bool   `json:"OpenWebSearch,omitempty" xml:"OpenWebSearch,omitempty"`
	SearchModel         *string `json:"SearchModel,omitempty" xml:"SearchModel,omitempty"`
	SearchStrategy      *string `json:"SearchStrategy,omitempty" xml:"SearchStrategy,omitempty"`
	// example:
	//
	// xxx
	TextModal        *string                                                        `json:"TextModal,omitempty" xml:"TextModal,omitempty"`
	UserPromptParams []*ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams `json:"UserPromptParams,omitempty" xml:"UserPromptParams,omitempty" type:"Repeated"`
	UserQueryParams  []*ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams  `json:"UserQueryParams,omitempty" xml:"UserQueryParams,omitempty" type:"Repeated"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfig) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetAudioModel() *string {
	return s.AudioModel
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetEnableIntentRecognize() *bool {
	return s.EnableIntentRecognize
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetEnableTransition() *bool {
	return s.EnableTransition
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetFunctionCalling() []*ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling {
	return s.FunctionCalling
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetHistoryLimit() *string {
	return s.HistoryLimit
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetIntentOnlySwitch() *bool {
	return s.IntentOnlySwitch
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetLanguage() *string {
	return s.Language
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetMcpServers() []*ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	return s.McpServers
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetModelType() *string {
	return s.ModelType
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetOpenFunctionCalling() *bool {
	return s.OpenFunctionCalling
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetOpenMcp() *bool {
	return s.OpenMcp
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetOpenMemory() *bool {
	return s.OpenMemory
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetOpenWebSearch() *bool {
	return s.OpenWebSearch
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetSearchModel() *string {
	return s.SearchModel
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetSearchStrategy() *string {
	return s.SearchStrategy
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetTextModal() *string {
	return s.TextModal
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetUserPromptParams() []*ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams {
	return s.UserPromptParams
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) GetUserQueryParams() []*ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams {
	return s.UserQueryParams
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetAudioModel(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.AudioModel = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetEnableIntentRecognize(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.EnableIntentRecognize = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetEnableTransition(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.EnableTransition = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetFunctionCalling(v []*ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.FunctionCalling = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetHistoryLimit(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.HistoryLimit = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetIntentOnlySwitch(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.IntentOnlySwitch = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetLanguage(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.Language = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetMcpServers(v []*ListMmAppResponseBodyAppInfoListModelConfigMcpServers) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.McpServers = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetModelType(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.ModelType = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetOpenFunctionCalling(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.OpenFunctionCalling = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetOpenMcp(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.OpenMcp = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetOpenMemory(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.OpenMemory = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetOpenWebSearch(v bool) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.OpenWebSearch = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetSearchModel(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.SearchModel = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetSearchStrategy(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.SearchStrategy = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetTextModal(v string) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.TextModal = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetUserPromptParams(v []*ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.UserPromptParams = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) SetUserQueryParams(v []*ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) *ListMmAppResponseBodyAppInfoListModelConfig {
	s.UserQueryParams = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfig) Validate() error {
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
	if s.UserQueryParams != nil {
		for _, item := range s.UserQueryParams {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling struct {
	Function *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction `json:"Function,omitempty" xml:"Function,omitempty" type:"Struct"`
	Type     *string                                                             `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) GetFunction() *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction {
	return s.Function
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) GetType() *string {
	return s.Type
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) SetFunction(v *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling {
	s.Function = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) SetType(v string) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling {
	s.Type = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCalling) Validate() error {
	if s.Function != nil {
		if err := s.Function.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction struct {
	Description *string                                                                       `json:"Description,omitempty" xml:"Description,omitempty"`
	Name        *string                                                                       `json:"Name,omitempty" xml:"Name,omitempty"`
	Parameters  *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) GetDescription() *string {
	return s.Description
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) GetName() *string {
	return s.Name
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) GetParameters() *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters {
	return s.Parameters
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) SetDescription(v string) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction {
	s.Description = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) SetName(v string) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction {
	s.Name = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) SetParameters(v *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction {
	s.Parameters = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunction) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters struct {
	Properties map[string]*AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue `json:"Properties,omitempty" xml:"Properties,omitempty"`
	Required   *string                                                                            `json:"Required,omitempty" xml:"Required,omitempty"`
	Type       *string                                                                            `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) GetProperties() map[string]*AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue {
	return s.Properties
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) GetRequired() *string {
	return s.Required
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) GetType() *string {
	return s.Type
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) SetProperties(v map[string]*AppInfoListModelConfigFunctionCallingFunctionParametersPropertiesValue) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters {
	s.Properties = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) SetRequired(v string) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters {
	s.Required = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) SetType(v string) *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters {
	s.Type = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigFunctionCallingFunctionParameters) Validate() error {
	return dara.Validate(s)
}

type ListMmAppResponseBodyAppInfoListModelConfigMcpServers struct {
	AllowedTools  []*string          `json:"AllowedTools,omitempty" xml:"AllowedTools,omitempty" type:"Repeated"`
	Authorization *string            `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
	Headers       map[string]*string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	ServerLabel   *string            `json:"ServerLabel,omitempty" xml:"ServerLabel,omitempty"`
	ServerUrl     *string            `json:"ServerUrl,omitempty" xml:"ServerUrl,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigMcpServers) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GetAllowedTools() []*string {
	return s.AllowedTools
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GetAuthorization() *string {
	return s.Authorization
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GetServerLabel() *string {
	return s.ServerLabel
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) GetServerUrl() *string {
	return s.ServerUrl
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) SetAllowedTools(v []*string) *ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	s.AllowedTools = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) SetAuthorization(v string) *ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	s.Authorization = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) SetHeaders(v map[string]*string) *ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	s.Headers = v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) SetServerLabel(v string) *ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	s.ServerLabel = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) SetServerUrl(v string) *ListMmAppResponseBodyAppInfoListModelConfigMcpServers {
	s.ServerUrl = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigMcpServers) Validate() error {
	return dara.Validate(s)
}

type ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams struct {
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	Description  *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Type         *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) GetDescription() *string {
	return s.Description
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) GetName() *string {
	return s.Name
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) GetType() *string {
	return s.Type
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) SetDefaultValue(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams {
	s.DefaultValue = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) SetDescription(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams {
	s.Description = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) SetName(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams {
	s.Name = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) SetType(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams {
	s.Type = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserPromptParams) Validate() error {
	return dara.Validate(s)
}

type ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams struct {
	DefaultValue *string `json:"DefaultValue,omitempty" xml:"DefaultValue,omitempty"`
	Description  *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name         *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Type         *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) String() string {
	return dara.Prettify(s)
}

func (s ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) GoString() string {
	return s.String()
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) GetDescription() *string {
	return s.Description
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) GetName() *string {
	return s.Name
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) GetType() *string {
	return s.Type
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) SetDefaultValue(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams {
	s.DefaultValue = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) SetDescription(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams {
	s.Description = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) SetName(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams {
	s.Name = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) SetType(v string) *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams {
	s.Type = &v
	return s
}

func (s *ListMmAppResponseBodyAppInfoListModelConfigUserQueryParams) Validate() error {
	return dara.Validate(s)
}
