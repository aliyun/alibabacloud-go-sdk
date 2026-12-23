// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgents(v []*string) *CreateSessionScanTaskRequest
	GetAgents() []*string
	SetAllPositions(v bool) *CreateSessionScanTaskRequest
	GetAllPositions() *bool
	SetAnalysis(v *CreateSessionScanTaskRequestAnalysis) *CreateSessionScanTaskRequest
	GetAnalysis() *CreateSessionScanTaskRequestAnalysis
	SetAnalysisType(v string) *CreateSessionScanTaskRequest
	GetAnalysisType() *string
	SetAppToken(v string) *CreateSessionScanTaskRequest
	GetAppToken() *string
	SetExecutionMode(v string) *CreateSessionScanTaskRequest
	GetExecutionMode() *string
	SetFixedWindow(v *CreateSessionScanTaskRequestFixedWindow) *CreateSessionScanTaskRequest
	GetFixedWindow() *CreateSessionScanTaskRequestFixedWindow
	SetGraphName(v string) *CreateSessionScanTaskRequest
	GetGraphName() *string
	SetIncludeCollaboration(v bool) *CreateSessionScanTaskRequest
	GetIncludeCollaboration() *bool
	SetMaxRetryCount(v int32) *CreateSessionScanTaskRequest
	GetMaxRetryCount() *int32
	SetName(v string) *CreateSessionScanTaskRequest
	GetName() *string
	SetOpsUserCode(v string) *CreateSessionScanTaskRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateSessionScanTaskRequest
	GetOpsUserId() *string
	SetRequestKey(v string) *CreateSessionScanTaskRequest
	GetRequestKey() *string
	SetSchedule(v *CreateSessionScanTaskRequestSchedule) *CreateSessionScanTaskRequest
	GetSchedule() *CreateSessionScanTaskRequestSchedule
	SetScope(v *CreateSessionScanTaskRequestScope) *CreateSessionScanTaskRequest
	GetScope() *CreateSessionScanTaskRequestScope
	SetStartImmediately(v bool) *CreateSessionScanTaskRequest
	GetStartImmediately() *bool
	SetTenantId(v string) *CreateSessionScanTaskRequest
	GetTenantId() *string
}

type CreateSessionScanTaskRequest struct {
	// The technical names of the positions. An empty array indicates no restrictions on positions.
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
	// The analysis configuration. Required for custom analysis. Disabled for semantic optimization.
	//
	// example:
	//
	// {"scenario":"FEEDBACK","prompt":"Summarize the reasons for user thumbs-down"}
	Analysis *CreateSessionScanTaskRequestAnalysis `json:"analysis,omitempty" xml:"analysis,omitempty" type:"Struct"`
	// The analysis type. Valid values:
	//
	// - SEMANTIC: Semantic optimization.
	//
	// - CUSTOM_ANALYSIS: Custom analysis.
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
	// The execution mode. Valid values:
	//
	// - MANUAL: Manual.
	//
	// - SCHEDULED: Scheduled.
	//
	// This parameter is required.
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The fixed time window. Required for manual tasks. The interval between the start and end time must be greater than zero and no more than 30 days.
	//
	// example:
	//
	// {"start":"2026-12-12T00:00:00Z","end":"2026-12-13T00:00:00Z"}
	FixedWindow *CreateSessionScanTaskRequestFixedWindow `json:"fixedWindow,omitempty" xml:"fixedWindow,omitempty" type:"Struct"`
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
	// The task name. The name must be 1 to 30 characters in length after leading and trailing spaces are removed.
	//
	// This parameter is required.
	//
	// example:
	//
	// Weekly feedback analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier that corresponds to the identifier configured in the application credential, such as winnexo_uid, source_uid, or a user attribute code. Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The idempotency key for the same submission. Must be 1 to 128 characters in length. Use the original value for retries and a new value for new operations.
	//
	// This parameter is required.
	//
	// example:
	//
	// b67af4b4-23e9-4384-8bb1-1199fd2b67c4
	RequestKey *string `json:"requestKey,omitempty" xml:"requestKey,omitempty"`
	// The scheduling plan required for scheduled nodes. Scheduling is based on UTC+8.
	//
	// example:
	//
	// {"frequency":"WEEKLY","weekday":1,"runTime":"09:00","lookbackDays":7}
	Schedule *CreateSessionScanTaskRequestSchedule `json:"schedule,omitempty" xml:"schedule,omitempty" type:"Struct"`
	// The session scope. The union of personal and workspace scopes. At least one scope must be enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"personal":{"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}}
	Scope *CreateSessionScanTaskRequestScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
	// Specifies whether to submit the task for immediate first execution after creation. Default value: false. Can only be enabled for manual tasks.
	//
	// example:
	//
	// false
	StartImmediately *bool `json:"startImmediately,omitempty" xml:"startImmediately,omitempty"`
	// The tenant ID. This is a common parameter. If not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateSessionScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequest) GetAgents() []*string {
	return s.Agents
}

func (s *CreateSessionScanTaskRequest) GetAllPositions() *bool {
	return s.AllPositions
}

func (s *CreateSessionScanTaskRequest) GetAnalysis() *CreateSessionScanTaskRequestAnalysis {
	return s.Analysis
}

func (s *CreateSessionScanTaskRequest) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *CreateSessionScanTaskRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateSessionScanTaskRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *CreateSessionScanTaskRequest) GetFixedWindow() *CreateSessionScanTaskRequestFixedWindow {
	return s.FixedWindow
}

func (s *CreateSessionScanTaskRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *CreateSessionScanTaskRequest) GetIncludeCollaboration() *bool {
	return s.IncludeCollaboration
}

func (s *CreateSessionScanTaskRequest) GetMaxRetryCount() *int32 {
	return s.MaxRetryCount
}

func (s *CreateSessionScanTaskRequest) GetName() *string {
	return s.Name
}

func (s *CreateSessionScanTaskRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateSessionScanTaskRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateSessionScanTaskRequest) GetRequestKey() *string {
	return s.RequestKey
}

func (s *CreateSessionScanTaskRequest) GetSchedule() *CreateSessionScanTaskRequestSchedule {
	return s.Schedule
}

func (s *CreateSessionScanTaskRequest) GetScope() *CreateSessionScanTaskRequestScope {
	return s.Scope
}

func (s *CreateSessionScanTaskRequest) GetStartImmediately() *bool {
	return s.StartImmediately
}

func (s *CreateSessionScanTaskRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateSessionScanTaskRequest) SetAgents(v []*string) *CreateSessionScanTaskRequest {
	s.Agents = v
	return s
}

func (s *CreateSessionScanTaskRequest) SetAllPositions(v bool) *CreateSessionScanTaskRequest {
	s.AllPositions = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetAnalysis(v *CreateSessionScanTaskRequestAnalysis) *CreateSessionScanTaskRequest {
	s.Analysis = v
	return s
}

func (s *CreateSessionScanTaskRequest) SetAnalysisType(v string) *CreateSessionScanTaskRequest {
	s.AnalysisType = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetAppToken(v string) *CreateSessionScanTaskRequest {
	s.AppToken = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetExecutionMode(v string) *CreateSessionScanTaskRequest {
	s.ExecutionMode = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetFixedWindow(v *CreateSessionScanTaskRequestFixedWindow) *CreateSessionScanTaskRequest {
	s.FixedWindow = v
	return s
}

func (s *CreateSessionScanTaskRequest) SetGraphName(v string) *CreateSessionScanTaskRequest {
	s.GraphName = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetIncludeCollaboration(v bool) *CreateSessionScanTaskRequest {
	s.IncludeCollaboration = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetMaxRetryCount(v int32) *CreateSessionScanTaskRequest {
	s.MaxRetryCount = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetName(v string) *CreateSessionScanTaskRequest {
	s.Name = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetOpsUserCode(v string) *CreateSessionScanTaskRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetOpsUserId(v string) *CreateSessionScanTaskRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetRequestKey(v string) *CreateSessionScanTaskRequest {
	s.RequestKey = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetSchedule(v *CreateSessionScanTaskRequestSchedule) *CreateSessionScanTaskRequest {
	s.Schedule = v
	return s
}

func (s *CreateSessionScanTaskRequest) SetScope(v *CreateSessionScanTaskRequestScope) *CreateSessionScanTaskRequest {
	s.Scope = v
	return s
}

func (s *CreateSessionScanTaskRequest) SetStartImmediately(v bool) *CreateSessionScanTaskRequest {
	s.StartImmediately = &v
	return s
}

func (s *CreateSessionScanTaskRequest) SetTenantId(v string) *CreateSessionScanTaskRequest {
	s.TenantId = &v
	return s
}

func (s *CreateSessionScanTaskRequest) Validate() error {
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
	if s.Schedule != nil {
		if err := s.Schedule.Validate(); err != nil {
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

type CreateSessionScanTaskRequestAnalysis struct {
	// The model tier. Valid values:
	//
	// - LIGHT: Lightweight.
	//
	// - STANDARD: Standard (default).
	//
	// - FLAGSHIP: Flagship.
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
	// The IDs of the accessible reference files. Maximum: 20.
	//
	// example:
	//
	// ["file-01"]
	ReferenceFileIds []*string `json:"referenceFileIds,omitempty" xml:"referenceFileIds,omitempty" type:"Repeated"`
	// The analysis scenario. Valid values:
	//
	// - GENERAL: General analysis (default).
	//
	// - FEEDBACK: Thumbs-up/thumbs-down analysis.
	//
	// - CREDIT: Actual deduction analysis.
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The ordered text and skill reference segments. Maximum: 100.
	//
	// example:
	//
	// [{"type":"text","content":"Summarize the reasons by position"}]
	Segments []*CreateSessionScanTaskRequestAnalysisSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The referenced skill codes. Maximum: 20. Must be consistent with the ordered reference segments.
	//
	// example:
	//
	// ["sales-report"]
	SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
	// The skill code to be analyzed. Can only be specified for CREDIT analysis.
	//
	// example:
	//
	// sales-report
	TargetSkillCode *string `json:"targetSkillCode,omitempty" xml:"targetSkillCode,omitempty"`
}

func (s CreateSessionScanTaskRequestAnalysis) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestAnalysis) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestAnalysis) GetModelTier() *string {
	return s.ModelTier
}

func (s *CreateSessionScanTaskRequestAnalysis) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateSessionScanTaskRequestAnalysis) GetReferenceFileIds() []*string {
	return s.ReferenceFileIds
}

func (s *CreateSessionScanTaskRequestAnalysis) GetScenario() *string {
	return s.Scenario
}

func (s *CreateSessionScanTaskRequestAnalysis) GetSegments() []*CreateSessionScanTaskRequestAnalysisSegments {
	return s.Segments
}

func (s *CreateSessionScanTaskRequestAnalysis) GetSkillCodes() []*string {
	return s.SkillCodes
}

func (s *CreateSessionScanTaskRequestAnalysis) GetTargetSkillCode() *string {
	return s.TargetSkillCode
}

func (s *CreateSessionScanTaskRequestAnalysis) SetModelTier(v string) *CreateSessionScanTaskRequestAnalysis {
	s.ModelTier = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetPrompt(v string) *CreateSessionScanTaskRequestAnalysis {
	s.Prompt = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetReferenceFileIds(v []*string) *CreateSessionScanTaskRequestAnalysis {
	s.ReferenceFileIds = v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetScenario(v string) *CreateSessionScanTaskRequestAnalysis {
	s.Scenario = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetSegments(v []*CreateSessionScanTaskRequestAnalysisSegments) *CreateSessionScanTaskRequestAnalysis {
	s.Segments = v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetSkillCodes(v []*string) *CreateSessionScanTaskRequestAnalysis {
	s.SkillCodes = v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) SetTargetSkillCode(v string) *CreateSessionScanTaskRequestAnalysis {
	s.TargetSkillCode = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysis) Validate() error {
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

type CreateSessionScanTaskRequestAnalysisSegments struct {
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
	// The reference segment type. Valid values:
	//
	// - text: Text.
	//
	// - skill: Skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateSessionScanTaskRequestAnalysisSegments) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestAnalysisSegments) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) GetContent() *string {
	return s.Content
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) GetName() *string {
	return s.Name
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) GetSkillCode() *string {
	return s.SkillCode
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) GetType() *string {
	return s.Type
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) SetContent(v string) *CreateSessionScanTaskRequestAnalysisSegments {
	s.Content = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) SetName(v string) *CreateSessionScanTaskRequestAnalysisSegments {
	s.Name = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) SetSkillCode(v string) *CreateSessionScanTaskRequestAnalysisSegments {
	s.SkillCode = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) SetType(v string) *CreateSessionScanTaskRequestAnalysisSegments {
	s.Type = &v
	return s
}

func (s *CreateSessionScanTaskRequestAnalysisSegments) Validate() error {
	return dara.Validate(s)
}

type CreateSessionScanTaskRequestFixedWindow struct {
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

func (s CreateSessionScanTaskRequestFixedWindow) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestFixedWindow) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestFixedWindow) GetEnd() *string {
	return s.End
}

func (s *CreateSessionScanTaskRequestFixedWindow) GetStart() *string {
	return s.Start
}

func (s *CreateSessionScanTaskRequestFixedWindow) SetEnd(v string) *CreateSessionScanTaskRequestFixedWindow {
	s.End = &v
	return s
}

func (s *CreateSessionScanTaskRequestFixedWindow) SetStart(v string) *CreateSessionScanTaskRequestFixedWindow {
	s.Start = &v
	return s
}

func (s *CreateSessionScanTaskRequestFixedWindow) Validate() error {
	return dara.Validate(s)
}

type CreateSessionScanTaskRequestSchedule struct {
	// The schedule frequency. Valid values:
	//
	// - DAILY: Daily.
	//
	// - WEEKLY: Weekly.
	//
	// This parameter is required.
	//
	// example:
	//
	// WEEKLY
	Frequency *string `json:"frequency,omitempty" xml:"frequency,omitempty"`
	// The number of days to look back. Valid values: 1 to 30. Default value: 1 for daily schedules and 7 for weekly schedules.
	//
	// example:
	//
	// 7
	LookbackDays *int32 `json:"lookbackDays,omitempty" xml:"lookbackDays,omitempty"`
	// The runtime in UTC+8. Format: HH:mm.
	//
	// This parameter is required.
	//
	// example:
	//
	// 09:00
	RunTime *string `json:"runTime,omitempty" xml:"runTime,omitempty"`
	// The schedule time zone. Fixed to Asia/Shanghai.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// The day of the week. Valid values: 1 to 7, which represent Monday to Sunday. Required only for weekly schedules.
	//
	// example:
	//
	// 1
	Weekday *int32 `json:"weekday,omitempty" xml:"weekday,omitempty"`
}

func (s CreateSessionScanTaskRequestSchedule) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestSchedule) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestSchedule) GetFrequency() *string {
	return s.Frequency
}

func (s *CreateSessionScanTaskRequestSchedule) GetLookbackDays() *int32 {
	return s.LookbackDays
}

func (s *CreateSessionScanTaskRequestSchedule) GetRunTime() *string {
	return s.RunTime
}

func (s *CreateSessionScanTaskRequestSchedule) GetTimezone() *string {
	return s.Timezone
}

func (s *CreateSessionScanTaskRequestSchedule) GetWeekday() *int32 {
	return s.Weekday
}

func (s *CreateSessionScanTaskRequestSchedule) SetFrequency(v string) *CreateSessionScanTaskRequestSchedule {
	s.Frequency = &v
	return s
}

func (s *CreateSessionScanTaskRequestSchedule) SetLookbackDays(v int32) *CreateSessionScanTaskRequestSchedule {
	s.LookbackDays = &v
	return s
}

func (s *CreateSessionScanTaskRequestSchedule) SetRunTime(v string) *CreateSessionScanTaskRequestSchedule {
	s.RunTime = &v
	return s
}

func (s *CreateSessionScanTaskRequestSchedule) SetTimezone(v string) *CreateSessionScanTaskRequestSchedule {
	s.Timezone = &v
	return s
}

func (s *CreateSessionScanTaskRequestSchedule) SetWeekday(v int32) *CreateSessionScanTaskRequestSchedule {
	s.Weekday = &v
	return s
}

func (s *CreateSessionScanTaskRequestSchedule) Validate() error {
	return dara.Validate(s)
}

type CreateSessionScanTaskRequestScope struct {
	// The workspace session scope. If not specified, this scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Group *CreateSessionScanTaskRequestScopeGroup `json:"group,omitempty" xml:"group,omitempty" type:"Struct"`
	// The personal session scope. If not specified, this scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Personal *CreateSessionScanTaskRequestScopePersonal `json:"personal,omitempty" xml:"personal,omitempty" type:"Struct"`
}

func (s CreateSessionScanTaskRequestScope) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestScope) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestScope) GetGroup() *CreateSessionScanTaskRequestScopeGroup {
	return s.Group
}

func (s *CreateSessionScanTaskRequestScope) GetPersonal() *CreateSessionScanTaskRequestScopePersonal {
	return s.Personal
}

func (s *CreateSessionScanTaskRequestScope) SetGroup(v *CreateSessionScanTaskRequestScopeGroup) *CreateSessionScanTaskRequestScope {
	s.Group = v
	return s
}

func (s *CreateSessionScanTaskRequestScope) SetPersonal(v *CreateSessionScanTaskRequestScopePersonal) *CreateSessionScanTaskRequestScope {
	s.Personal = v
	return s
}

func (s *CreateSessionScanTaskRequestScope) Validate() error {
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

type CreateSessionScanTaskRequestScopeGroup struct {
	// The conversation types. Valid values:
	//
	// - CHAT: Regular conversation.
	//
	// - SKILL: Skill conversation.
	//
	// - AUTOMATION: Automation conversation.
	//
	// If left empty, no restrictions apply.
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
	// The feedback users for thumbs-up/thumbs-down analysis. Maximum: 200. If left empty, no restrictions apply.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*CreateSessionScanTaskRequestScopeGroupFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The initiator identifiers. If left empty, no restrictions apply. This parameter is disabled for thumbs-up/thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s CreateSessionScanTaskRequestScopeGroup) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestScopeGroup) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestScopeGroup) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *CreateSessionScanTaskRequestScopeGroup) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateSessionScanTaskRequestScopeGroup) GetFeedbackUsers() []*CreateSessionScanTaskRequestScopeGroupFeedbackUsers {
	return s.FeedbackUsers
}

func (s *CreateSessionScanTaskRequestScopeGroup) GetInitiators() []*string {
	return s.Initiators
}

func (s *CreateSessionScanTaskRequestScopeGroup) SetConversationTypes(v []*string) *CreateSessionScanTaskRequestScopeGroup {
	s.ConversationTypes = v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroup) SetEnabled(v bool) *CreateSessionScanTaskRequestScopeGroup {
	s.Enabled = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroup) SetFeedbackUsers(v []*CreateSessionScanTaskRequestScopeGroupFeedbackUsers) *CreateSessionScanTaskRequestScopeGroup {
	s.FeedbackUsers = v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroup) SetInitiators(v []*string) *CreateSessionScanTaskRequestScopeGroup {
	s.Initiators = v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroup) Validate() error {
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

type CreateSessionScanTaskRequestScopeGroupFeedbackUsers struct {
	// The feedback channel. Valid values:
	//
	// - PC: Platform user.
	//
	// - DINGTALK: DingTalk user.
	//
	// This parameter is required.
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The feedback user identifier within the channel.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateSessionScanTaskRequestScopeGroupFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestScopeGroupFeedbackUsers) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestScopeGroupFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *CreateSessionScanTaskRequestScopeGroupFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *CreateSessionScanTaskRequestScopeGroupFeedbackUsers) SetChannel(v string) *CreateSessionScanTaskRequestScopeGroupFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroupFeedbackUsers) SetUserId(v string) *CreateSessionScanTaskRequestScopeGroupFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopeGroupFeedbackUsers) Validate() error {
	return dara.Validate(s)
}

type CreateSessionScanTaskRequestScopePersonal struct {
	// The conversation types. Valid values:
	//
	// - CHAT: Regular conversation.
	//
	// - SKILL: Skill conversation.
	//
	// - AUTOMATION: Automation conversation.
	//
	// If left empty, no restrictions apply.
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
	// The feedback users for thumbs-up/thumbs-down analysis. Maximum: 200. If left empty, no restrictions apply.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*CreateSessionScanTaskRequestScopePersonalFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The initiator identifiers. If left empty, no restrictions apply. This parameter is disabled for thumbs-up/thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s CreateSessionScanTaskRequestScopePersonal) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestScopePersonal) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestScopePersonal) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *CreateSessionScanTaskRequestScopePersonal) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateSessionScanTaskRequestScopePersonal) GetFeedbackUsers() []*CreateSessionScanTaskRequestScopePersonalFeedbackUsers {
	return s.FeedbackUsers
}

func (s *CreateSessionScanTaskRequestScopePersonal) GetInitiators() []*string {
	return s.Initiators
}

func (s *CreateSessionScanTaskRequestScopePersonal) SetConversationTypes(v []*string) *CreateSessionScanTaskRequestScopePersonal {
	s.ConversationTypes = v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonal) SetEnabled(v bool) *CreateSessionScanTaskRequestScopePersonal {
	s.Enabled = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonal) SetFeedbackUsers(v []*CreateSessionScanTaskRequestScopePersonalFeedbackUsers) *CreateSessionScanTaskRequestScopePersonal {
	s.FeedbackUsers = v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonal) SetInitiators(v []*string) *CreateSessionScanTaskRequestScopePersonal {
	s.Initiators = v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonal) Validate() error {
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

type CreateSessionScanTaskRequestScopePersonalFeedbackUsers struct {
	// The feedback channel. Valid values:
	//
	// - PC: Platform user.
	//
	// - DINGTALK: DingTalk user.
	//
	// This parameter is required.
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The feedback user identifier within the channel.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s CreateSessionScanTaskRequestScopePersonalFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskRequestScopePersonalFeedbackUsers) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskRequestScopePersonalFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *CreateSessionScanTaskRequestScopePersonalFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *CreateSessionScanTaskRequestScopePersonalFeedbackUsers) SetChannel(v string) *CreateSessionScanTaskRequestScopePersonalFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonalFeedbackUsers) SetUserId(v string) *CreateSessionScanTaskRequestScopePersonalFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *CreateSessionScanTaskRequestScopePersonalFeedbackUsers) Validate() error {
	return dara.Validate(s)
}
