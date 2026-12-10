// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConversationMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetConversationMessagesResponseBodyData) *GetConversationMessagesResponseBody
	GetData() *GetConversationMessagesResponseBodyData
	SetErrorCode(v string) *GetConversationMessagesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetConversationMessagesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetConversationMessagesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetConversationMessagesResponseBody
	GetRequestId() *string
}

type GetConversationMessagesResponseBody struct {
	// The conversation message history and pagination information.
	Data *GetConversationMessagesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help identify the cause of the error.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not returned if the call is successful. If the call fails, a human-readable error description is returned.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The business status code. This field is not returned if the call is successful. If the call fails, the corresponding HTTP error code is returned, such as 400, 403, 404, or 500.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which uniquely identifies the request and can be used for troubleshooting and log correlation.
	//
	// example:
	//
	// A3F5B7C9-1D2E-4F6A-8B9C-0D1E2F3A4B5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetConversationMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBody) GetData() *GetConversationMessagesResponseBodyData {
	return s.Data
}

func (s *GetConversationMessagesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetConversationMessagesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetConversationMessagesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetConversationMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetConversationMessagesResponseBody) SetData(v *GetConversationMessagesResponseBodyData) *GetConversationMessagesResponseBody {
	s.Data = v
	return s
}

func (s *GetConversationMessagesResponseBody) SetErrorCode(v string) *GetConversationMessagesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetConversationMessagesResponseBody) SetErrorMsg(v string) *GetConversationMessagesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetConversationMessagesResponseBody) SetHttpCode(v int32) *GetConversationMessagesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetConversationMessagesResponseBody) SetRequestId(v string) *GetConversationMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetConversationMessagesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetConversationMessagesResponseBodyData struct {
	// The public failure information of the execution when reading a shared system scheduled task conversation.
	ExecutionError *GetConversationMessagesResponseBodyDataExecutionError `json:"executionError,omitempty" xml:"executionError,omitempty" type:"Struct"`
	// The maximum number of entries to return for this request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The list of messages, sorted by creation time.
	Messages []*GetConversationMessagesResponseBodyDataMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The pagination token for the next page. An empty string indicates that no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjUwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The refresh results of the analysis runs for this read operation. This field is returned only when the refreshRuns request parameter is set to true. It indicates the freshness of the refresh for this read operation and does not represent the execution results of the analysis jobs themselves.
	RunRefresh *GetConversationMessagesResponseBodyDataRunRefresh `json:"runRefresh,omitempty" xml:"runRefresh,omitempty" type:"Struct"`
	// The current status of the conversation. Valid values:
	//
	// - idle: Idle.
	//
	// - running: Running.
	//
	// - waiting_approval: Waiting for confirmation.
	//
	// - completed: Completed.
	//
	// - failed: Failed.
	//
	// - cancelled: Cancelled.
	//
	// example:
	//
	// idle
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetConversationMessagesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyData) GetExecutionError() *GetConversationMessagesResponseBodyDataExecutionError {
	return s.ExecutionError
}

func (s *GetConversationMessagesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetConversationMessagesResponseBodyData) GetMessages() []*GetConversationMessagesResponseBodyDataMessages {
	return s.Messages
}

func (s *GetConversationMessagesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *GetConversationMessagesResponseBodyData) GetRunRefresh() *GetConversationMessagesResponseBodyDataRunRefresh {
	return s.RunRefresh
}

func (s *GetConversationMessagesResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetConversationMessagesResponseBodyData) SetExecutionError(v *GetConversationMessagesResponseBodyDataExecutionError) *GetConversationMessagesResponseBodyData {
	s.ExecutionError = v
	return s
}

func (s *GetConversationMessagesResponseBodyData) SetMaxResults(v int32) *GetConversationMessagesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *GetConversationMessagesResponseBodyData) SetMessages(v []*GetConversationMessagesResponseBodyDataMessages) *GetConversationMessagesResponseBodyData {
	s.Messages = v
	return s
}

func (s *GetConversationMessagesResponseBodyData) SetNextToken(v string) *GetConversationMessagesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *GetConversationMessagesResponseBodyData) SetRunRefresh(v *GetConversationMessagesResponseBodyDataRunRefresh) *GetConversationMessagesResponseBodyData {
	s.RunRefresh = v
	return s
}

func (s *GetConversationMessagesResponseBodyData) SetStatus(v string) *GetConversationMessagesResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetConversationMessagesResponseBodyData) Validate() error {
	if s.ExecutionError != nil {
		if err := s.ExecutionError.Validate(); err != nil {
			return err
		}
	}
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RunRefresh != nil {
		if err := s.RunRefresh.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetConversationMessagesResponseBodyDataExecutionError struct {
	// The public error code of the system task execution, which can be used to distinguish timeouts from other execution failures.
	//
	// example:
	//
	// AGENT_EXECUTION_FAILED
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The cause of the failure that can be displayed to the user.
	//
	// example:
	//
	// This analysis could not be completed. Please try again later.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The original request ID of the system task execution, which can be used to locate the failure.
	//
	// example:
	//
	// ma-exec-01jf8t2k6z1r3h5n7q9xb2cd4e
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Specifies whether the failed system task can be retried.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
}

func (s GetConversationMessagesResponseBodyDataExecutionError) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyDataExecutionError) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) GetCode() *string {
	return s.Code
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) GetMessage() *string {
	return s.Message
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) GetRequestId() *string {
	return s.RequestId
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) SetCode(v string) *GetConversationMessagesResponseBodyDataExecutionError {
	s.Code = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) SetMessage(v string) *GetConversationMessagesResponseBodyDataExecutionError {
	s.Message = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) SetRequestId(v string) *GetConversationMessagesResponseBodyDataExecutionError {
	s.RequestId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) SetRetryable(v bool) *GetConversationMessagesResponseBodyDataExecutionError {
	s.Retryable = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataExecutionError) Validate() error {
	return dara.Validate(s)
}

type GetConversationMessagesResponseBodyDataMessages struct {
	// The presentation snapshot of the final reply, which includes segmented content and reference information used to render the final answer.
	//
	// example:
	//
	// {"version":1,"answerId":"answer:9f8e7d6c5b4a39281706f5e4d3c2b1a0","revision":1,"status":"completed","segments":[{"id":"answer:9f8e7d6c5b4a39281706f5e4d3c2b1a0:0","type":"markdown","text":"The analysis of sales trends over the past 30 days is as follows.\n\n"},{"id":"answer:9f8e7d6c5b4a39281706f5e4d3c2b1a0:1","type":"artifact_ref","state":"resolved","title":"Sales Trend Analysis Report for the Past 30 Days","artifactId":"01J5ZKQ8M7N2P4R6T8V0W2X4Y6","blockId":"report_0123456789abcdef0123456789abcdef","sha256":"a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0"}]}
	AnswerPresentation map[string]interface{} `json:"answerPresentation,omitempty" xml:"answerPresentation,omitempty"`
	// The list of structured content blocks of the message, which carry the reasoning process, execution progress, pending confirmation operations, and analysis artifacts.
	Blocks []*GetConversationMessagesResponseBodyDataMessagesBlocks `json:"blocks,omitempty" xml:"blocks,omitempty" type:"Repeated"`
	// The task command and display status selected by the server for this turn, which is used to restore the task entry point during history playback.
	CommandSelection *GetConversationMessagesResponseBodyDataMessagesCommandSelection `json:"commandSelection,omitempty" xml:"commandSelection,omitempty" type:"Struct"`
	// The text content of the message.
	//
	// example:
	//
	// The analysis of sales trends over the past 30 days is complete. See the chart below for the results
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The time when the message was created. The time is displayed in UTC and follows the RFC 3339 format, such as 2026-08-27T08:53:38.000Z.
	//
	// example:
	//
	// 2026-08-27T08:53:38.000Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The message ID.
	//
	// example:
	//
	// msg_assistant_0123456789abcdef0123456789abcdef
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name of the MaxCompute project associated with the message. This field is an empty string if no project is associated.
	//
	// example:
	//
	// odps_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The role of the message. Valid values:
	//
	// - user: User message.
	//
	// - assistant: Agent reply.
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The status of the message. Valid values:
	//
	// - running: Generating.
	//
	// - completed: Completed.
	//
	// - failed: Failed.
	//
	// - cancelled: Cancelled.
	//
	// - partial: Partially completed.
	//
	// example:
	//
	// completed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of message timeline entries, which record text snippets and content block references in chronological order to restore the complete display of the message.
	Timeline []map[string]interface{} `json:"timeline,omitempty" xml:"timeline,omitempty" type:"Repeated"`
	// The ID of the turn to which the message belongs. Messages generated by the same request share the same turn.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	TurnId *string `json:"turnId,omitempty" xml:"turnId,omitempty"`
	// The workflow stage results associated with the current message. The workflowId field identifies the workflow, and the stage field identifies the stage. The remaining fields are determined by the workflow and stage. For example, text deduplication returns the collected configurations and the parameters that still need to be supplemented during the planning stage.
	//
	// example:
	//
	// {"workflowId":"text-dedup","stage":"plan","plan":{"project":"demo_project","schema":"default","mode":"training"},"missing":["table","id","text"]}
	WorkflowResult map[string]interface{} `json:"workflowResult,omitempty" xml:"workflowResult,omitempty"`
	// The data format version of the workflow results, which is used to parse workflowResult. The current version is 1.
	//
	// example:
	//
	// 1
	WorkflowResultVersion *int32 `json:"workflowResultVersion,omitempty" xml:"workflowResultVersion,omitempty"`
}

func (s GetConversationMessagesResponseBodyDataMessages) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyDataMessages) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetAnswerPresentation() map[string]interface{} {
	return s.AnswerPresentation
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetBlocks() []*GetConversationMessagesResponseBodyDataMessagesBlocks {
	return s.Blocks
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetCommandSelection() *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	return s.CommandSelection
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetContent() *string {
	return s.Content
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetId() *string {
	return s.Id
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetRole() *string {
	return s.Role
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetStatus() *string {
	return s.Status
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetTimeline() []map[string]interface{} {
	return s.Timeline
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetTurnId() *string {
	return s.TurnId
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetWorkflowResult() map[string]interface{} {
	return s.WorkflowResult
}

func (s *GetConversationMessagesResponseBodyDataMessages) GetWorkflowResultVersion() *int32 {
	return s.WorkflowResultVersion
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetAnswerPresentation(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessages {
	s.AnswerPresentation = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetBlocks(v []*GetConversationMessagesResponseBodyDataMessagesBlocks) *GetConversationMessagesResponseBodyDataMessages {
	s.Blocks = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetCommandSelection(v *GetConversationMessagesResponseBodyDataMessagesCommandSelection) *GetConversationMessagesResponseBodyDataMessages {
	s.CommandSelection = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetContent(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.Content = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetCreatedAt(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.CreatedAt = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetId(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.Id = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetProjectName(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.ProjectName = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetRole(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.Role = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetStatus(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.Status = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetTimeline(v []map[string]interface{}) *GetConversationMessagesResponseBodyDataMessages {
	s.Timeline = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetTurnId(v string) *GetConversationMessagesResponseBodyDataMessages {
	s.TurnId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetWorkflowResult(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessages {
	s.WorkflowResult = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) SetWorkflowResultVersion(v int32) *GetConversationMessagesResponseBodyDataMessages {
	s.WorkflowResultVersion = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessages) Validate() error {
	if s.Blocks != nil {
		for _, item := range s.Blocks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.CommandSelection != nil {
		if err := s.CommandSelection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetConversationMessagesResponseBodyDataMessagesBlocks struct {
	// The text content of the content block.
	//
	// example:
	//
	// Executing SQL query..
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The structured data of the content block, which varies depending on the type. For example, a progress block contains tool references, inputs and outputs, and execution duration, while an action block contains the details of the pending confirmation operation.
	//
	// example:
	//
	// {"tool":{"name":"sql_execute","label":"SQL Execute","callId":"call_9f8e7d6c5b4a39281706f5e4d3c2b1a0"},"input":{"sql":"SELECT ds, SUM(amount) AS total FROM sales WHERE ds >= \"20260801\" GROUP BY ds ORDER BY ds;"},"output":{"kind":"json","value":{"rowCount":30},"truncated":false},"timing":{"startedAt":1756284818000,"finishedAt":1756284825000,"durationMs":7000}}
	Data map[string]interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The content block ID.
	//
	// example:
	//
	// progress_0123456789abcdef0123456789abcdef
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The role of the message to which the content block belongs, such as assistant.
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The source information of the content block, which may include the SQL statement used to generate the block, associated tables, and project name.
	//
	// example:
	//
	// {"projectName":"odps_project","sql":"SELECT ds, SUM(amount) AS total FROM sales WHERE ds >= \"20260801\" GROUP BY ds ORDER BY ds;","executionId":"20260827085338123abcdefg","tables":["odps_project.sales"],"generatedAt":1756284818}
	Source map[string]interface{} `json:"source,omitempty" xml:"source,omitempty"`
	// The status of the content block. Valid values:
	//
	// - ready: Ready.
	//
	// - running: Running.
	//
	// - completed: Completed.
	//
	// - error: Error.
	//
	// - cancelled: Cancelled.
	//
	// - required: Pending confirmation.
	//
	// - resolved: Resolved.
	//
	// - rejected: Rejected.
	//
	// - expired: Expired.
	//
	// - partial: Partially completed.
	//
	// example:
	//
	// completed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The title of the content block.
	//
	// example:
	//
	// Execute SQL query
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The type of the content block. Valid values:
	//
	// - table: Table.
	//
	// - progress: Execution progress.
	//
	// - reasoning: Reasoning process.
	//
	// - action: Pending confirmation operation.
	//
	// - agent_handoff: Agent handoff.
	//
	// - chart: Chart.
	//
	// - dashboard: Dashboard.
	//
	// - report: Report.
	//
	// - dataset: Dataset.
	//
	// - sql: SQL.
	//
	// - python: Python.
	//
	// - maxframe: MaxFrame.
	//
	// - udf: UDF.
	//
	// example:
	//
	// progress
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetConversationMessagesResponseBodyDataMessagesBlocks) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyDataMessagesBlocks) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetContent() *string {
	return s.Content
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetData() map[string]interface{} {
	return s.Data
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetId() *string {
	return s.Id
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetRole() *string {
	return s.Role
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetSource() map[string]interface{} {
	return s.Source
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetStatus() *string {
	return s.Status
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetTitle() *string {
	return s.Title
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) GetType() *string {
	return s.Type
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetContent(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Content = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetData(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Data = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetId(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Id = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetRole(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Role = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetSource(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Source = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetStatus(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Status = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetTitle(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Title = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) SetType(v string) *GetConversationMessagesResponseBodyDataMessagesBlocks {
	s.Type = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesBlocks) Validate() error {
	return dara.Validate(s)
}

type GetConversationMessagesResponseBodyDataMessagesCommandSelection struct {
	// The analysis mode for this turn. Valid values:
	//
	// - standard: Standard mode.
	//
	// - deep: Deep analysis mode.
	//
	// example:
	//
	// standard
	AnalysisMode *string `json:"analysisMode,omitempty" xml:"analysisMode,omitempty"`
	// The ID of the selected preset command. This field is not returned if no command is selected.
	//
	// example:
	//
	// task.analyze
	CommandId *string `json:"commandId,omitempty" xml:"commandId,omitempty"`
	// The ID of the business domain associated with the command.
	//
	// example:
	//
	// domain-sales
	DomainId *string `json:"domainId,omitempty" xml:"domainId,omitempty"`
	// The name of the skill associated with the command.
	//
	// example:
	//
	// sales-analysis
	SkillName *string `json:"skillName,omitempty" xml:"skillName,omitempty"`
	// The command selection status. Valid values:
	//
	// - accepted: Accepted.
	//
	// - activated: Activated.
	//
	// - rejected: Rejected.
	//
	// example:
	//
	// activated
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the turn to which the command selection belongs.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	TurnId *string `json:"turnId,omitempty" xml:"turnId,omitempty"`
	// The workflow plan draft saved for the current conversation turn. The plan field contains the collected configurations, the missing field lists the parameters that still need to be supplemented, and the planVersion field identifies the saved plan version.
	//
	// example:
	//
	// {"workflowId":"text-dedup","stage":"plan","plan":{"project":"demo_project","schema":"default","mode":"training"},"missing":["table","id","text"],"planVersion":"pv-example"}
	WorkflowDraft map[string]interface{} `json:"workflowDraft,omitempty" xml:"workflowDraft,omitempty"`
	// The workflow execution information for the current conversation turn. The executionId field identifies this execution, the planVersion field associates the plan used, the action field indicates the executed operation, and the status field indicates whether the execution is accepted, started, or succeeded.
	//
	// example:
	//
	// {"executionId":"run-0123456789abcdef0123456789abcdef","planVersion":"pv-example","action":"sample","status":"started"}
	WorkflowExecution map[string]interface{} `json:"workflowExecution,omitempty" xml:"workflowExecution,omitempty"`
	// The ID of the Solutions workflow associated with the command.
	//
	// example:
	//
	// wf-sales-review
	WorkflowId *string `json:"workflowId,omitempty" xml:"workflowId,omitempty"`
}

func (s GetConversationMessagesResponseBodyDataMessagesCommandSelection) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyDataMessagesCommandSelection) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetAnalysisMode() *string {
	return s.AnalysisMode
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetCommandId() *string {
	return s.CommandId
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetDomainId() *string {
	return s.DomainId
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetSkillName() *string {
	return s.SkillName
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetStatus() *string {
	return s.Status
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetTurnId() *string {
	return s.TurnId
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetWorkflowDraft() map[string]interface{} {
	return s.WorkflowDraft
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetWorkflowExecution() map[string]interface{} {
	return s.WorkflowExecution
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) GetWorkflowId() *string {
	return s.WorkflowId
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetAnalysisMode(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.AnalysisMode = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetCommandId(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.CommandId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetDomainId(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.DomainId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetSkillName(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.SkillName = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetStatus(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.Status = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetTurnId(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.TurnId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetWorkflowDraft(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.WorkflowDraft = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetWorkflowExecution(v map[string]interface{}) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.WorkflowExecution = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) SetWorkflowId(v string) *GetConversationMessagesResponseBodyDataMessagesCommandSelection {
	s.WorkflowId = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataMessagesCommandSelection) Validate() error {
	return dara.Validate(s)
}

type GetConversationMessagesResponseBodyDataRunRefresh struct {
	// The list of IDs of the runs that were successfully refreshed. A maximum of five IDs are returned.
	RefreshedRunIds []*string `json:"refreshedRunIds,omitempty" xml:"refreshedRunIds,omitempty" type:"Repeated"`
	// The refresh status. Valid values:
	//
	// - refreshed: Refreshed.
	//
	// - partial: Partially refreshed.
	//
	// - unconfirmed: Unconfirmed.
	//
	// - not_needed: No refresh needed.
	//
	// example:
	//
	// refreshed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of IDs of the runs whose latest status could not be confirmed. A maximum of five IDs are returned.
	UnconfirmedRunIds []*string `json:"unconfirmedRunIds,omitempty" xml:"unconfirmedRunIds,omitempty" type:"Repeated"`
}

func (s GetConversationMessagesResponseBodyDataRunRefresh) String() string {
	return dara.Prettify(s)
}

func (s GetConversationMessagesResponseBodyDataRunRefresh) GoString() string {
	return s.String()
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) GetRefreshedRunIds() []*string {
	return s.RefreshedRunIds
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) GetStatus() *string {
	return s.Status
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) GetUnconfirmedRunIds() []*string {
	return s.UnconfirmedRunIds
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) SetRefreshedRunIds(v []*string) *GetConversationMessagesResponseBodyDataRunRefresh {
	s.RefreshedRunIds = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) SetStatus(v string) *GetConversationMessagesResponseBodyDataRunRefresh {
	s.Status = &v
	return s
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) SetUnconfirmedRunIds(v []*string) *GetConversationMessagesResponseBodyDataRunRefresh {
	s.UnconfirmedRunIds = v
	return s
}

func (s *GetConversationMessagesResponseBodyDataRunRefresh) Validate() error {
	return dara.Validate(s)
}
