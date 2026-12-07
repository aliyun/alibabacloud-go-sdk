// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatSseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentType(v string) *ChatSseRequest
	GetAgentType() *string
	SetAnalysisMode(v string) *ChatSseRequest
	GetAnalysisMode() *string
	SetAnalysisRunId(v string) *ChatSseRequest
	GetAnalysisRunId() *string
	SetChatId(v string) *ChatSseRequest
	GetChatId() *string
	SetCommandId(v string) *ChatSseRequest
	GetCommandId() *string
	SetDashboardContext(v string) *ChatSseRequest
	GetDashboardContext() *string
	SetProjectName(v string) *ChatSseRequest
	GetProjectName() *string
	SetProjectSchemaModel(v string) *ChatSseRequest
	GetProjectSchemaModel() *string
	SetPrompt(v string) *ChatSseRequest
	GetPrompt() *string
	SetReportOnCompletion(v bool) *ChatSseRequest
	GetReportOnCompletion() *bool
	SetSchemaName(v string) *ChatSseRequest
	GetSchemaName() *string
	SetSemanticPackId(v string) *ChatSseRequest
	GetSemanticPackId() *string
	SetSource(v string) *ChatSseRequest
	GetSource() *string
	SetWorkflowRequest(v string) *ChatSseRequest
	GetWorkflowRequest() *string
}

type ChatSseRequest struct {
	// The type of the agent. Valid values: MaxAgent (default, MaxCompute intelligent assistant) and DataAgent (data analytics agent).
	//
	// example:
	//
	// DataAgent
	AgentType *string `json:"agentType,omitempty" xml:"agentType,omitempty"`
	// The analysis mode of DataAgent. Valid values: standard (standard mode, where the agent directly reasons and calls tools to complete the analysis) and deep (deep analysis mode, which delegates execution to the deep analysis engine). If you leave this parameter empty, the default mode is used.
	//
	// example:
	//
	// standard
	AnalysisMode *string `json:"analysisMode,omitempty" xml:"analysisMode,omitempty"`
	// The ID of an existing analysis run. The value is a 32-character lowercase hexadecimal string. This parameter is used only to re-initiate an interpretation for a completed analysis run. This parameter cannot be used together with prompt, commandId, reportOnCompletion, or the deep mode. Otherwise, a 400 error is returned.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	AnalysisRunId *string `json:"analysisRunId,omitempty" xml:"analysisRunId,omitempty"`
	// The unique identifier for a multi-turn conversation. Conversations with the same chatId share the same context. The value must start with a lowercase letter or a digit, and can contain lowercase letters, digits, underscores (_), and hyphens (-). The length is 1 to 64 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1ee04bea-0488-46b6-b85b-827e3cd37e55
	ChatId *string `json:"chatId,omitempty" xml:"chatId,omitempty"`
	// The ID of the preset command. This parameter is used to directly trigger a published command or Solutions workflow. You can call the GetAgentCommands operation to query active commands. When commandId is specified, the analysis pattern and node input are determined by the command definition.
	//
	// example:
	//
	// task.analyze
	CommandId *string `json:"commandId,omitempty" xml:"commandId,omitempty"`
	// The JSON string passed when starting a new standard DataAgent conversation in a dashboard. The value can be up to 32,768 characters in length. It includes the dashboard ID `dashboardId`, current version `version`, operation intent `intent` (`read` for interpretation, `modify` for modification), and optional `clientFilters` (up to 40 items). You must also provide `prompt`, set `agentType` to `DataAgent`, and omit the command, run ID, and automatic report options.
	//
	// example:
	//
	// {"dashboardId":"01J8ZYK0Q4M5N6P7R8S9T0V1W2","version":1,"intent":"read"}
	DashboardContext *string `json:"dashboardContext,omitempty" xml:"dashboardContext,omitempty"`
	// The name of the MaxCompute project. This parameter is used to specify the project context for the current conversation.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The identifier of the project schema model. The server does not use this parameter in the current version. Specifying this parameter does not affect the call result.
	//
	// example:
	//
	// default
	ProjectSchemaModel *string `json:"projectSchemaModel,omitempty" xml:"projectSchemaModel,omitempty"`
	// The user\"s question. This parameter can be left empty when used with commandId, as the task input is provided by the preset command.
	//
	// example:
	//
	// What projects do I have
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// Specifies whether to automatically generate an interpretation report after the command execute is completed. If you set this parameter to true, commandId must point to a Solutions workflow. Otherwise, a 400 error is returned. Default value: false.
	ReportOnCompletion *bool `json:"reportOnCompletion,omitempty" xml:"reportOnCompletion,omitempty"`
	// The name of the MaxCompute schema. This parameter is used to specify the schema context for the current conversation in the three-level model (project.schema.table).
	//
	// example:
	//
	// default
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
	// The ID of the semantic pack. This parameter is used to specify the semantic pack context for DataAgent analysis. This parameter is optional. If you leave this parameter empty, no semantic pack is specified.
	//
	// example:
	//
	// pack-sales
	SemanticPackId *string `json:"semanticPackId,omitempty" xml:"semanticPackId,omitempty"`
	// The identifier of the call source. This parameter is passed to the agent context along with the request to mark the channel from which the current conversation is initiated.
	//
	// example:
	//
	// openapi
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The workflow operation request. The value is a JSON string. This parameter is used to submit structured confirmation information for trial runs or full executions. The gateway verifies the confirmation ID, plan version, and source run record. This parameter is not required for regular conversations.
	//
	// example:
	//
	// {"action":"sample","confirmation":{"id":"550e8400-e29b-41d4-a716-446655440000","planVersion":"<saved plan version>"}}
	WorkflowRequest *string `json:"workflowRequest,omitempty" xml:"workflowRequest,omitempty"`
}

func (s ChatSseRequest) String() string {
	return dara.Prettify(s)
}

func (s ChatSseRequest) GoString() string {
	return s.String()
}

func (s *ChatSseRequest) GetAgentType() *string {
	return s.AgentType
}

func (s *ChatSseRequest) GetAnalysisMode() *string {
	return s.AnalysisMode
}

func (s *ChatSseRequest) GetAnalysisRunId() *string {
	return s.AnalysisRunId
}

func (s *ChatSseRequest) GetChatId() *string {
	return s.ChatId
}

func (s *ChatSseRequest) GetCommandId() *string {
	return s.CommandId
}

func (s *ChatSseRequest) GetDashboardContext() *string {
	return s.DashboardContext
}

func (s *ChatSseRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ChatSseRequest) GetProjectSchemaModel() *string {
	return s.ProjectSchemaModel
}

func (s *ChatSseRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *ChatSseRequest) GetReportOnCompletion() *bool {
	return s.ReportOnCompletion
}

func (s *ChatSseRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ChatSseRequest) GetSemanticPackId() *string {
	return s.SemanticPackId
}

func (s *ChatSseRequest) GetSource() *string {
	return s.Source
}

func (s *ChatSseRequest) GetWorkflowRequest() *string {
	return s.WorkflowRequest
}

func (s *ChatSseRequest) SetAgentType(v string) *ChatSseRequest {
	s.AgentType = &v
	return s
}

func (s *ChatSseRequest) SetAnalysisMode(v string) *ChatSseRequest {
	s.AnalysisMode = &v
	return s
}

func (s *ChatSseRequest) SetAnalysisRunId(v string) *ChatSseRequest {
	s.AnalysisRunId = &v
	return s
}

func (s *ChatSseRequest) SetChatId(v string) *ChatSseRequest {
	s.ChatId = &v
	return s
}

func (s *ChatSseRequest) SetCommandId(v string) *ChatSseRequest {
	s.CommandId = &v
	return s
}

func (s *ChatSseRequest) SetDashboardContext(v string) *ChatSseRequest {
	s.DashboardContext = &v
	return s
}

func (s *ChatSseRequest) SetProjectName(v string) *ChatSseRequest {
	s.ProjectName = &v
	return s
}

func (s *ChatSseRequest) SetProjectSchemaModel(v string) *ChatSseRequest {
	s.ProjectSchemaModel = &v
	return s
}

func (s *ChatSseRequest) SetPrompt(v string) *ChatSseRequest {
	s.Prompt = &v
	return s
}

func (s *ChatSseRequest) SetReportOnCompletion(v bool) *ChatSseRequest {
	s.ReportOnCompletion = &v
	return s
}

func (s *ChatSseRequest) SetSchemaName(v string) *ChatSseRequest {
	s.SchemaName = &v
	return s
}

func (s *ChatSseRequest) SetSemanticPackId(v string) *ChatSseRequest {
	s.SemanticPackId = &v
	return s
}

func (s *ChatSseRequest) SetSource(v string) *ChatSseRequest {
	s.Source = &v
	return s
}

func (s *ChatSseRequest) SetWorkflowRequest(v string) *ChatSseRequest {
	s.WorkflowRequest = &v
	return s
}

func (s *ChatSseRequest) Validate() error {
	return dara.Validate(s)
}
