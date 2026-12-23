// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgents(v []*string) *UpdateSessionScanTaskRequest
	GetAgents() []*string
	SetAllPositions(v bool) *UpdateSessionScanTaskRequest
	GetAllPositions() *bool
	SetAnalysis(v *UpdateSessionScanTaskRequestAnalysis) *UpdateSessionScanTaskRequest
	GetAnalysis() *UpdateSessionScanTaskRequestAnalysis
	SetAnalysisType(v string) *UpdateSessionScanTaskRequest
	GetAnalysisType() *string
	SetAppToken(v string) *UpdateSessionScanTaskRequest
	GetAppToken() *string
	SetConfirmScopeChange(v bool) *UpdateSessionScanTaskRequest
	GetConfirmScopeChange() *bool
	SetDefinitionId(v string) *UpdateSessionScanTaskRequest
	GetDefinitionId() *string
	SetExecutionMode(v string) *UpdateSessionScanTaskRequest
	GetExecutionMode() *string
	SetFixedWindow(v *UpdateSessionScanTaskRequestFixedWindow) *UpdateSessionScanTaskRequest
	GetFixedWindow() *UpdateSessionScanTaskRequestFixedWindow
	SetGraphName(v string) *UpdateSessionScanTaskRequest
	GetGraphName() *string
	SetIncludeCollaboration(v bool) *UpdateSessionScanTaskRequest
	GetIncludeCollaboration() *bool
	SetMaxRetryCount(v int32) *UpdateSessionScanTaskRequest
	GetMaxRetryCount() *int32
	SetName(v string) *UpdateSessionScanTaskRequest
	GetName() *string
	SetOpsUserCode(v string) *UpdateSessionScanTaskRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateSessionScanTaskRequest
	GetOpsUserId() *string
	SetScope(v *UpdateSessionScanTaskRequestScope) *UpdateSessionScanTaskRequest
	GetScope() *UpdateSessionScanTaskRequestScope
	SetTenantId(v string) *UpdateSessionScanTaskRequest
	GetTenantId() *string
	SetVersion(v int32) *UpdateSessionScanTaskRequest
	GetVersion() *int32
}

type UpdateSessionScanTaskRequest struct {
	// The technical names of the positions. If an empty array is passed, all positions are included by default.
	//
	// example:
	//
	// ["sales"]
	Agents []*string `json:"agents,omitempty" xml:"agents,omitempty" type:"Repeated"`
	// Specifies whether to select all positions. Default value: true when no positions are specified.
	//
	// example:
	//
	// true
	AllPositions *bool `json:"allPositions,omitempty" xml:"allPositions,omitempty"`
	// The analysis configuration required for custom analysis. This parameter is disabled for semantic optimization.
	//
	// example:
	//
	// {"scenario":"FEEDBACK","prompt":"Summarize the reasons for user thumbs-down"}
	Analysis *UpdateSessionScanTaskRequestAnalysis `json:"analysis,omitempty" xml:"analysis,omitempty" type:"Struct"`
	// The analysis type. Valid values: SEMANTIC for semantic optimization and CUSTOM_ANALYSIS for custom analysis.
	//
	// This parameter is required.
	//
	// example:
	//
	// CUSTOM_ANALYSIS
	AnalysisType *string `json:"analysisType,omitempty" xml:"analysisType,omitempty"`
	// The platform application token issued by the console. If specified, the task is executed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether to confirm the upgrade of the data extraction criteria for historical scans. Default value: false. This feature is enabled only after confirmation.
	//
	// example:
	//
	// false
	ConfirmScopeChange *bool `json:"confirmScopeChange,omitempty" xml:"confirmScopeChange,omitempty"`
	// The ID of the task definition, which is returned by the create or list task operation. The value is a positive integer in text format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The execution mode. Only manual tasks can be updated. Set the value to MANUAL.
	//
	// This parameter is required.
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The fixed time window required for manual tasks. The interval between the start time and end time must be greater than zero and no more than 30 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"start":"2026-12-12T00:00:00Z","end":"2026-12-13T00:00:00Z"}
	FixedWindow *UpdateSessionScanTaskRequestFixedWindow `json:"fixedWindow,omitempty" xml:"fixedWindow,omitempty" type:"Struct"`
	// The technical name of the graph associated with the analysis.
	//
	// example:
	//
	// sales
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// Specifies whether to include collaboration groups. Default value: true when no positions are specified.
	//
	// example:
	//
	// true
	IncludeCollaboration *bool `json:"includeCollaboration,omitempty" xml:"includeCollaboration,omitempty"`
	// The number of additional retries after an execution failure. Valid values: 1 to 5. Default value: 1.
	//
	// example:
	//
	// 1
	MaxRetryCount *int32 `json:"maxRetryCount,omitempty" xml:"maxRetryCount,omitempty"`
	// The name of the task. The name must be 1 to 30 characters in length after leading and trailing spaces are removed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Weekly feedback analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials, such as winnexo_uid, source_uid, or user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The session scope. The union of personal and workspace scopes. At least one scope must be enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"personal":{"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}}
	Scope *UpdateSessionScanTaskRequestScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The current version of the task. When updating, pass the version number returned by the most recent query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateSessionScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequest) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequest) GetAgents() []*string {
	return s.Agents
}

func (s *UpdateSessionScanTaskRequest) GetAllPositions() *bool {
	return s.AllPositions
}

func (s *UpdateSessionScanTaskRequest) GetAnalysis() *UpdateSessionScanTaskRequestAnalysis {
	return s.Analysis
}

func (s *UpdateSessionScanTaskRequest) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *UpdateSessionScanTaskRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateSessionScanTaskRequest) GetConfirmScopeChange() *bool {
	return s.ConfirmScopeChange
}

func (s *UpdateSessionScanTaskRequest) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *UpdateSessionScanTaskRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *UpdateSessionScanTaskRequest) GetFixedWindow() *UpdateSessionScanTaskRequestFixedWindow {
	return s.FixedWindow
}

func (s *UpdateSessionScanTaskRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *UpdateSessionScanTaskRequest) GetIncludeCollaboration() *bool {
	return s.IncludeCollaboration
}

func (s *UpdateSessionScanTaskRequest) GetMaxRetryCount() *int32 {
	return s.MaxRetryCount
}

func (s *UpdateSessionScanTaskRequest) GetName() *string {
	return s.Name
}

func (s *UpdateSessionScanTaskRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateSessionScanTaskRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateSessionScanTaskRequest) GetScope() *UpdateSessionScanTaskRequestScope {
	return s.Scope
}

func (s *UpdateSessionScanTaskRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateSessionScanTaskRequest) GetVersion() *int32 {
	return s.Version
}

func (s *UpdateSessionScanTaskRequest) SetAgents(v []*string) *UpdateSessionScanTaskRequest {
	s.Agents = v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetAllPositions(v bool) *UpdateSessionScanTaskRequest {
	s.AllPositions = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetAnalysis(v *UpdateSessionScanTaskRequestAnalysis) *UpdateSessionScanTaskRequest {
	s.Analysis = v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetAnalysisType(v string) *UpdateSessionScanTaskRequest {
	s.AnalysisType = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetAppToken(v string) *UpdateSessionScanTaskRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetConfirmScopeChange(v bool) *UpdateSessionScanTaskRequest {
	s.ConfirmScopeChange = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetDefinitionId(v string) *UpdateSessionScanTaskRequest {
	s.DefinitionId = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetExecutionMode(v string) *UpdateSessionScanTaskRequest {
	s.ExecutionMode = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetFixedWindow(v *UpdateSessionScanTaskRequestFixedWindow) *UpdateSessionScanTaskRequest {
	s.FixedWindow = v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetGraphName(v string) *UpdateSessionScanTaskRequest {
	s.GraphName = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetIncludeCollaboration(v bool) *UpdateSessionScanTaskRequest {
	s.IncludeCollaboration = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetMaxRetryCount(v int32) *UpdateSessionScanTaskRequest {
	s.MaxRetryCount = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetName(v string) *UpdateSessionScanTaskRequest {
	s.Name = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetOpsUserCode(v string) *UpdateSessionScanTaskRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetOpsUserId(v string) *UpdateSessionScanTaskRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetScope(v *UpdateSessionScanTaskRequestScope) *UpdateSessionScanTaskRequest {
	s.Scope = v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetTenantId(v string) *UpdateSessionScanTaskRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) SetVersion(v int32) *UpdateSessionScanTaskRequest {
	s.Version = &v
	return s
}

func (s *UpdateSessionScanTaskRequest) Validate() error {
	if s.Analysis != nil {
		if err := s.Analysis.Validate(); err != nil {
			return err
		}
	}
	if s.FixedWindow != nil {
		if err := s.FixedWindow.Validate(); err != nil {
			return err
		}
	}
	if s.Scope != nil {
		if err := s.Scope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSessionScanTaskRequestAnalysis struct {
	// The model tier. Valid values: LIGHT for lightweight, STANDARD for standard (default), and FLAGSHIP for flagship.
	//
	// example:
	//
	// STANDARD
	ModelTier *string `json:"modelTier,omitempty" xml:"modelTier,omitempty"`
	// The analysis prompt. This parameter cannot be empty and can contain up to 20,000 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Summarize the reasons for user thumbs-down
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The IDs of the accessible reference files. A maximum of 20 IDs can be specified.
	//
	// example:
	//
	// ["file-01"]
	ReferenceFileIds []*string `json:"referenceFileIds,omitempty" xml:"referenceFileIds,omitempty" type:"Repeated"`
	// The analysis scenario. Valid values: GENERAL for general analysis (default), FEEDBACK for thumbs-up and thumbs-down analysis, and CREDIT for actual deduction analysis.
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The ordered text and skill reference segments. A maximum of 100 segments can be specified.
	//
	// example:
	//
	// [{"type":"text","content":"Summarize the reasons by position"}]
	Segments []*UpdateSessionScanTaskRequestAnalysisSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The codes of the referenced skills. A maximum of 20 codes can be specified, which must be consistent with the ordered reference segments.
	//
	// example:
	//
	// ["sales-report"]
	SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
	// The code of the skill to be analyzed. This parameter can be specified only for CREDIT analysis.
	//
	// example:
	//
	// sales-report
	TargetSkillCode *string `json:"targetSkillCode,omitempty" xml:"targetSkillCode,omitempty"`
}

func (s UpdateSessionScanTaskRequestAnalysis) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestAnalysis) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetModelTier() *string {
	return s.ModelTier
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetPrompt() *string {
	return s.Prompt
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetReferenceFileIds() []*string {
	return s.ReferenceFileIds
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetScenario() *string {
	return s.Scenario
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetSegments() []*UpdateSessionScanTaskRequestAnalysisSegments {
	return s.Segments
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetSkillCodes() []*string {
	return s.SkillCodes
}

func (s *UpdateSessionScanTaskRequestAnalysis) GetTargetSkillCode() *string {
	return s.TargetSkillCode
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetModelTier(v string) *UpdateSessionScanTaskRequestAnalysis {
	s.ModelTier = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetPrompt(v string) *UpdateSessionScanTaskRequestAnalysis {
	s.Prompt = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetReferenceFileIds(v []*string) *UpdateSessionScanTaskRequestAnalysis {
	s.ReferenceFileIds = v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetScenario(v string) *UpdateSessionScanTaskRequestAnalysis {
	s.Scenario = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetSegments(v []*UpdateSessionScanTaskRequestAnalysisSegments) *UpdateSessionScanTaskRequestAnalysis {
	s.Segments = v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetSkillCodes(v []*string) *UpdateSessionScanTaskRequestAnalysis {
	s.SkillCodes = v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) SetTargetSkillCode(v string) *UpdateSessionScanTaskRequestAnalysis {
	s.TargetSkillCode = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysis) Validate() error {
	if s.Segments != nil {
		for _, item := range s.Segments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateSessionScanTaskRequestAnalysisSegments struct {
	// The text content. This parameter cannot be empty and can contain up to 20,000 characters.
	//
	// example:
	//
	// Summarize the reasons by position
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The display name of the skill reference segment.
	//
	// example:
	//
	// Sales report
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The unique code of the skill.
	//
	// example:
	//
	// sales-report
	SkillCode *string `json:"skillCode,omitempty" xml:"skillCode,omitempty"`
	// The type of the reference segment. Valid values: text for text and skill for skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateSessionScanTaskRequestAnalysisSegments) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestAnalysisSegments) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) GetContent() *string {
	return s.Content
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) GetName() *string {
	return s.Name
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) GetSkillCode() *string {
	return s.SkillCode
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) GetType() *string {
	return s.Type
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) SetContent(v string) *UpdateSessionScanTaskRequestAnalysisSegments {
	s.Content = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) SetName(v string) *UpdateSessionScanTaskRequestAnalysisSegments {
	s.Name = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) SetSkillCode(v string) *UpdateSessionScanTaskRequestAnalysisSegments {
	s.SkillCode = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) SetType(v string) *UpdateSessionScanTaskRequestAnalysisSegments {
	s.Type = &v
	return s
}

func (s *UpdateSessionScanTaskRequestAnalysisSegments) Validate() error {
	return dara.Validate(s)
}

type UpdateSessionScanTaskRequestFixedWindow struct {
	// The exclusive end time in ISO 8601 format with time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-13T00:00:00Z
	End *string `json:"end,omitempty" xml:"end,omitempty"`
	// The inclusive start time in ISO 8601 format with time zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-12T00:00:00Z
	Start *string `json:"start,omitempty" xml:"start,omitempty"`
}

func (s UpdateSessionScanTaskRequestFixedWindow) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestFixedWindow) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestFixedWindow) GetEnd() *string {
	return s.End
}

func (s *UpdateSessionScanTaskRequestFixedWindow) GetStart() *string {
	return s.Start
}

func (s *UpdateSessionScanTaskRequestFixedWindow) SetEnd(v string) *UpdateSessionScanTaskRequestFixedWindow {
	s.End = &v
	return s
}

func (s *UpdateSessionScanTaskRequestFixedWindow) SetStart(v string) *UpdateSessionScanTaskRequestFixedWindow {
	s.Start = &v
	return s
}

func (s *UpdateSessionScanTaskRequestFixedWindow) Validate() error {
	return dara.Validate(s)
}

type UpdateSessionScanTaskRequestScope struct {
	// The workspace session scope. If not specified, this scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Group *UpdateSessionScanTaskRequestScopeGroup `json:"group,omitempty" xml:"group,omitempty" type:"Struct"`
	// The personal session scope. If not specified, this scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Personal *UpdateSessionScanTaskRequestScopePersonal `json:"personal,omitempty" xml:"personal,omitempty" type:"Struct"`
}

func (s UpdateSessionScanTaskRequestScope) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestScope) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestScope) GetGroup() *UpdateSessionScanTaskRequestScopeGroup {
	return s.Group
}

func (s *UpdateSessionScanTaskRequestScope) GetPersonal() *UpdateSessionScanTaskRequestScopePersonal {
	return s.Personal
}

func (s *UpdateSessionScanTaskRequestScope) SetGroup(v *UpdateSessionScanTaskRequestScopeGroup) *UpdateSessionScanTaskRequestScope {
	s.Group = v
	return s
}

func (s *UpdateSessionScanTaskRequestScope) SetPersonal(v *UpdateSessionScanTaskRequestScopePersonal) *UpdateSessionScanTaskRequestScope {
	s.Personal = v
	return s
}

func (s *UpdateSessionScanTaskRequestScope) Validate() error {
	if s.Group != nil {
		if err := s.Group.Validate(); err != nil {
			return err
		}
	}
	if s.Personal != nil {
		if err := s.Personal.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSessionScanTaskRequestScopeGroup struct {
	// The conversation types. Valid values: CHAT for regular conversations, SKILL for skill conversations, and AUTOMATION for automation conversations. If left empty, all types are included.
	//
	// example:
	//
	// ["CHAT"]
	ConversationTypes []*string `json:"conversationTypes,omitempty" xml:"conversationTypes,omitempty" type:"Repeated"`
	// Specifies whether to enable this scope. Default value: false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The users who provide feedback for thumbs-up and thumbs-down analysis. A maximum of 200 users can be specified. If left empty, all users are included.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*UpdateSessionScanTaskRequestScopeGroupFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The identifiers of the initiators. If left empty, all initiators are included. This parameter is disabled for thumbs-up and thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s UpdateSessionScanTaskRequestScopeGroup) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestScopeGroup) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestScopeGroup) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *UpdateSessionScanTaskRequestScopeGroup) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateSessionScanTaskRequestScopeGroup) GetFeedbackUsers() []*UpdateSessionScanTaskRequestScopeGroupFeedbackUsers {
	return s.FeedbackUsers
}

func (s *UpdateSessionScanTaskRequestScopeGroup) GetInitiators() []*string {
	return s.Initiators
}

func (s *UpdateSessionScanTaskRequestScopeGroup) SetConversationTypes(v []*string) *UpdateSessionScanTaskRequestScopeGroup {
	s.ConversationTypes = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroup) SetEnabled(v bool) *UpdateSessionScanTaskRequestScopeGroup {
	s.Enabled = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroup) SetFeedbackUsers(v []*UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) *UpdateSessionScanTaskRequestScopeGroup {
	s.FeedbackUsers = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroup) SetInitiators(v []*string) *UpdateSessionScanTaskRequestScopeGroup {
	s.Initiators = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroup) Validate() error {
	if s.FeedbackUsers != nil {
		for _, item := range s.FeedbackUsers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateSessionScanTaskRequestScopeGroupFeedbackUsers struct {
	// The feedback channel. Valid values: PC for platform users and DINGTALK for DingTalk users.
	//
	// This parameter is required.
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The identifier of the user who provides feedback within the channel.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) SetChannel(v string) *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) SetUserId(v string) *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopeGroupFeedbackUsers) Validate() error {
	return dara.Validate(s)
}

type UpdateSessionScanTaskRequestScopePersonal struct {
	// The conversation types. Valid values: CHAT for regular conversations, SKILL for skill conversations, and AUTOMATION for automation conversations. If left empty, all types are included.
	//
	// example:
	//
	// ["CHAT"]
	ConversationTypes []*string `json:"conversationTypes,omitempty" xml:"conversationTypes,omitempty" type:"Repeated"`
	// Specifies whether to enable this scope. Default value: false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The users who provide feedback for thumbs-up and thumbs-down analysis. A maximum of 200 users can be specified. If left empty, all users are included.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*UpdateSessionScanTaskRequestScopePersonalFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The identifiers of the initiators. If left empty, all initiators are included. This parameter is disabled for thumbs-up and thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s UpdateSessionScanTaskRequestScopePersonal) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestScopePersonal) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestScopePersonal) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *UpdateSessionScanTaskRequestScopePersonal) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateSessionScanTaskRequestScopePersonal) GetFeedbackUsers() []*UpdateSessionScanTaskRequestScopePersonalFeedbackUsers {
	return s.FeedbackUsers
}

func (s *UpdateSessionScanTaskRequestScopePersonal) GetInitiators() []*string {
	return s.Initiators
}

func (s *UpdateSessionScanTaskRequestScopePersonal) SetConversationTypes(v []*string) *UpdateSessionScanTaskRequestScopePersonal {
	s.ConversationTypes = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonal) SetEnabled(v bool) *UpdateSessionScanTaskRequestScopePersonal {
	s.Enabled = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonal) SetFeedbackUsers(v []*UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) *UpdateSessionScanTaskRequestScopePersonal {
	s.FeedbackUsers = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonal) SetInitiators(v []*string) *UpdateSessionScanTaskRequestScopePersonal {
	s.Initiators = v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonal) Validate() error {
	if s.FeedbackUsers != nil {
		for _, item := range s.FeedbackUsers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateSessionScanTaskRequestScopePersonalFeedbackUsers struct {
	// The feedback channel. Valid values: PC for platform users and DINGTALK for DingTalk users.
	//
	// This parameter is required.
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The identifier of the user who provides feedback within the channel.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) SetChannel(v string) *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) SetUserId(v string) *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *UpdateSessionScanTaskRequestScopePersonalFeedbackUsers) Validate() error {
	return dara.Validate(s)
}
