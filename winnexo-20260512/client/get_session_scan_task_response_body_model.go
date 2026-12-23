// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgents(v []*string) *GetSessionScanTaskResponseBody
	GetAgents() []*string
	SetAllPositions(v bool) *GetSessionScanTaskResponseBody
	GetAllPositions() *bool
	SetAnalysis(v *GetSessionScanTaskResponseBodyAnalysis) *GetSessionScanTaskResponseBody
	GetAnalysis() *GetSessionScanTaskResponseBodyAnalysis
	SetAnalysisType(v string) *GetSessionScanTaskResponseBody
	GetAnalysisType() *string
	SetBlockedReason(v string) *GetSessionScanTaskResponseBody
	GetBlockedReason() *string
	SetCanEdit(v bool) *GetSessionScanTaskResponseBody
	GetCanEdit() *bool
	SetCanRun(v bool) *GetSessionScanTaskResponseBody
	GetCanRun() *bool
	SetCode(v string) *GetSessionScanTaskResponseBody
	GetCode() *string
	SetDefinitionId(v string) *GetSessionScanTaskResponseBody
	GetDefinitionId() *string
	SetExecutionMode(v string) *GetSessionScanTaskResponseBody
	GetExecutionMode() *string
	SetFixedWindow(v *GetSessionScanTaskResponseBodyFixedWindow) *GetSessionScanTaskResponseBody
	GetFixedWindow() *GetSessionScanTaskResponseBodyFixedWindow
	SetGraphName(v string) *GetSessionScanTaskResponseBody
	GetGraphName() *string
	SetIncludeCollaboration(v bool) *GetSessionScanTaskResponseBody
	GetIncludeCollaboration() *bool
	SetMaxRetryCount(v int32) *GetSessionScanTaskResponseBody
	GetMaxRetryCount() *int32
	SetMessage(v string) *GetSessionScanTaskResponseBody
	GetMessage() *string
	SetName(v string) *GetSessionScanTaskResponseBody
	GetName() *string
	SetNextRunAt(v string) *GetSessionScanTaskResponseBody
	GetNextRunAt() *string
	SetRequestId(v string) *GetSessionScanTaskResponseBody
	GetRequestId() *string
	SetRequiresScopeConfirmation(v bool) *GetSessionScanTaskResponseBody
	GetRequiresScopeConfirmation() *bool
	SetScenario(v string) *GetSessionScanTaskResponseBody
	GetScenario() *string
	SetSchedule(v *GetSessionScanTaskResponseBodySchedule) *GetSessionScanTaskResponseBody
	GetSchedule() *GetSessionScanTaskResponseBodySchedule
	SetScheduleEnabled(v bool) *GetSessionScanTaskResponseBody
	GetScheduleEnabled() *bool
	SetScope(v *GetSessionScanTaskResponseBodyScope) *GetSessionScanTaskResponseBody
	GetScope() *GetSessionScanTaskResponseBodyScope
	SetScopeSemantics(v string) *GetSessionScanTaskResponseBody
	GetScopeSemantics() *string
	SetUpdatedAt(v string) *GetSessionScanTaskResponseBody
	GetUpdatedAt() *string
	SetVersion(v int32) *GetSessionScanTaskResponseBody
	GetVersion() *int32
}

type GetSessionScanTaskResponseBody struct {
	// The technical names of the positions. If you pass an empty array, all positions are included by default.
	//
	// example:
	//
	// ["sales"]
	Agents []*string `json:"agents,omitempty" xml:"agents,omitempty" type:"Repeated"`
	// Specifies whether to select all positions. If no position is specified, this feature is enabled by default.
	//
	// example:
	//
	// true
	AllPositions *bool `json:"allPositions,omitempty" xml:"allPositions,omitempty"`
	// The analysis configuration required for custom analysis. This field is disabled for semantic optimization.
	//
	// example:
	//
	// {"scenario":"FEEDBACK","prompt":"Summarize the reasons why users give a thumbs-down"}
	Analysis *GetSessionScanTaskResponseBodyAnalysis `json:"analysis,omitempty" xml:"analysis,omitempty" type:"Struct"`
	// The analysis type. Valid values:
	//
	// - SEMANTIC: semantic optimization
	//
	// - CUSTOM_ANALYSIS: custom analysis
	//
	// example:
	//
	// CUSTOM_ANALYSIS
	AnalysisType *string `json:"analysisType,omitempty" xml:"analysisType,omitempty"`
	// The identifier of the reason why the operation cannot be performed. This field is empty when the operation can be performed.
	//
	// example:
	//
	// ANALYSIS_RESULT_NOT_READY
	BlockedReason *string `json:"blockedReason,omitempty" xml:"blockedReason,omitempty"`
	// Specifies whether you are allowed to edit the current manual task.
	//
	// example:
	//
	// true
	CanEdit *bool `json:"canEdit,omitempty" xml:"canEdit,omitempty"`
	// Specifies whether you are allowed to manually run the current manual task.
	//
	// example:
	//
	// true
	CanRun *bool `json:"canRun,omitempty" xml:"canRun,omitempty"`
	// The business status code. A value of 200 indicates success. A failure returns a backend error code, such as ERR.	- or InvalidParameter.*.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The task definition ID returned by the create operation or the task list. The value must be a positive integer in string format.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The execution mode. Valid values:
	//
	// - MANUAL: manual execution
	//
	// - SCHEDULED: scheduled execution
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The fixed time window required for manual tasks. The interval between the start time and the end time must be greater than zero and cannot exceed 30 days.
	//
	// example:
	//
	// {"start":"2026-12-12T00:00:00Z","end":"2026-12-13T00:00:00Z"}
	FixedWindow *GetSessionScanTaskResponseBodyFixedWindow `json:"fixedWindow,omitempty" xml:"fixedWindow,omitempty" type:"Struct"`
	// The technical name of the graph associated with the analysis.
	//
	// example:
	//
	// sales
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// Specifies whether to include collaboration groups. If no position is specified, this feature is enabled by default.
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
	// The error description. This field is empty when the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The task name. The name must be 1 to 30 characters in length after leading and trailing spaces are removed.
	//
	// example:
	//
	// Weekly feedback analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The next scheduled execution time in UTC. This field is empty when the scheduled plan is disabled.
	//
	// example:
	//
	// 2026-12-21T01:00:00Z
	NextRunAt *string `json:"nextRunAt,omitempty" xml:"nextRunAt,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Specifies whether you need to confirm the change in the data extraction criteria for historical tasks.
	//
	// example:
	//
	// false
	RequiresScopeConfirmation *bool `json:"requiresScopeConfirmation,omitempty" xml:"requiresScopeConfirmation,omitempty"`
	// The analysis scenario. Valid values:
	//
	// - GENERAL: general analysis. This is the default value.
	//
	// - FEEDBACK: thumbs-up and thumbs-down analysis
	//
	// - CREDIT: actual deduction analysis
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The execution plan required for scheduled nodes. Scheduling is based on UTC+8.
	//
	// example:
	//
	// {"frequency":"WEEKLY","weekday":1,"runTime":"09:00","lookbackDays":7}
	Schedule *GetSessionScanTaskResponseBodySchedule `json:"schedule,omitempty" xml:"schedule,omitempty" type:"Struct"`
	// Specifies whether the scheduled plan is enabled. If this feature is disabled, scheduled execution is not triggered.
	//
	// example:
	//
	// false
	ScheduleEnabled *bool `json:"scheduleEnabled,omitempty" xml:"scheduleEnabled,omitempty"`
	// The session scope. The union of personal and workspace scopes is used. At least one scope must be enabled.
	//
	// example:
	//
	// {"personal":{"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}}
	Scope *GetSessionScanTaskResponseBodyScope `json:"scope,omitempty" xml:"scope,omitempty" type:"Struct"`
	// The time criteria for data extraction. The time is calculated based on the conversation creation time, response time, or feedback time.
	//
	// example:
	//
	// FEEDBACK_TIME_V1
	ScopeSemantics *string `json:"scopeSemantics,omitempty" xml:"scopeSemantics,omitempty"`
	// The most recent update time of the configuration. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The current task version. When you update the task, pass the version number returned by the most recent query.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetSessionScanTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBody) GetAgents() []*string {
	return s.Agents
}

func (s *GetSessionScanTaskResponseBody) GetAllPositions() *bool {
	return s.AllPositions
}

func (s *GetSessionScanTaskResponseBody) GetAnalysis() *GetSessionScanTaskResponseBodyAnalysis {
	return s.Analysis
}

func (s *GetSessionScanTaskResponseBody) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *GetSessionScanTaskResponseBody) GetBlockedReason() *string {
	return s.BlockedReason
}

func (s *GetSessionScanTaskResponseBody) GetCanEdit() *bool {
	return s.CanEdit
}

func (s *GetSessionScanTaskResponseBody) GetCanRun() *bool {
	return s.CanRun
}

func (s *GetSessionScanTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSessionScanTaskResponseBody) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *GetSessionScanTaskResponseBody) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *GetSessionScanTaskResponseBody) GetFixedWindow() *GetSessionScanTaskResponseBodyFixedWindow {
	return s.FixedWindow
}

func (s *GetSessionScanTaskResponseBody) GetGraphName() *string {
	return s.GraphName
}

func (s *GetSessionScanTaskResponseBody) GetIncludeCollaboration() *bool {
	return s.IncludeCollaboration
}

func (s *GetSessionScanTaskResponseBody) GetMaxRetryCount() *int32 {
	return s.MaxRetryCount
}

func (s *GetSessionScanTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSessionScanTaskResponseBody) GetName() *string {
	return s.Name
}

func (s *GetSessionScanTaskResponseBody) GetNextRunAt() *string {
	return s.NextRunAt
}

func (s *GetSessionScanTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionScanTaskResponseBody) GetRequiresScopeConfirmation() *bool {
	return s.RequiresScopeConfirmation
}

func (s *GetSessionScanTaskResponseBody) GetScenario() *string {
	return s.Scenario
}

func (s *GetSessionScanTaskResponseBody) GetSchedule() *GetSessionScanTaskResponseBodySchedule {
	return s.Schedule
}

func (s *GetSessionScanTaskResponseBody) GetScheduleEnabled() *bool {
	return s.ScheduleEnabled
}

func (s *GetSessionScanTaskResponseBody) GetScope() *GetSessionScanTaskResponseBodyScope {
	return s.Scope
}

func (s *GetSessionScanTaskResponseBody) GetScopeSemantics() *string {
	return s.ScopeSemantics
}

func (s *GetSessionScanTaskResponseBody) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetSessionScanTaskResponseBody) GetVersion() *int32 {
	return s.Version
}

func (s *GetSessionScanTaskResponseBody) SetAgents(v []*string) *GetSessionScanTaskResponseBody {
	s.Agents = v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetAllPositions(v bool) *GetSessionScanTaskResponseBody {
	s.AllPositions = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetAnalysis(v *GetSessionScanTaskResponseBodyAnalysis) *GetSessionScanTaskResponseBody {
	s.Analysis = v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetAnalysisType(v string) *GetSessionScanTaskResponseBody {
	s.AnalysisType = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetBlockedReason(v string) *GetSessionScanTaskResponseBody {
	s.BlockedReason = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetCanEdit(v bool) *GetSessionScanTaskResponseBody {
	s.CanEdit = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetCanRun(v bool) *GetSessionScanTaskResponseBody {
	s.CanRun = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetCode(v string) *GetSessionScanTaskResponseBody {
	s.Code = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetDefinitionId(v string) *GetSessionScanTaskResponseBody {
	s.DefinitionId = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetExecutionMode(v string) *GetSessionScanTaskResponseBody {
	s.ExecutionMode = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetFixedWindow(v *GetSessionScanTaskResponseBodyFixedWindow) *GetSessionScanTaskResponseBody {
	s.FixedWindow = v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetGraphName(v string) *GetSessionScanTaskResponseBody {
	s.GraphName = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetIncludeCollaboration(v bool) *GetSessionScanTaskResponseBody {
	s.IncludeCollaboration = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetMaxRetryCount(v int32) *GetSessionScanTaskResponseBody {
	s.MaxRetryCount = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetMessage(v string) *GetSessionScanTaskResponseBody {
	s.Message = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetName(v string) *GetSessionScanTaskResponseBody {
	s.Name = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetNextRunAt(v string) *GetSessionScanTaskResponseBody {
	s.NextRunAt = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetRequestId(v string) *GetSessionScanTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetRequiresScopeConfirmation(v bool) *GetSessionScanTaskResponseBody {
	s.RequiresScopeConfirmation = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetScenario(v string) *GetSessionScanTaskResponseBody {
	s.Scenario = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetSchedule(v *GetSessionScanTaskResponseBodySchedule) *GetSessionScanTaskResponseBody {
	s.Schedule = v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetScheduleEnabled(v bool) *GetSessionScanTaskResponseBody {
	s.ScheduleEnabled = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetScope(v *GetSessionScanTaskResponseBodyScope) *GetSessionScanTaskResponseBody {
	s.Scope = v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetScopeSemantics(v string) *GetSessionScanTaskResponseBody {
	s.ScopeSemantics = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetUpdatedAt(v string) *GetSessionScanTaskResponseBody {
	s.UpdatedAt = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) SetVersion(v int32) *GetSessionScanTaskResponseBody {
	s.Version = &v
	return s
}

func (s *GetSessionScanTaskResponseBody) Validate() error {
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

type GetSessionScanTaskResponseBodyAnalysis struct {
	// The model tier. Valid values:
	//
	// - LIGHT: lightweight
	//
	// - STANDARD: standard. This is the default value.
	//
	// - FLAGSHIP: flagship
	//
	// example:
	//
	// STANDARD
	ModelTier *string `json:"modelTier,omitempty" xml:"modelTier,omitempty"`
	// The analysis prompt. This field cannot be empty and can contain up to 20,000 characters.
	//
	// example:
	//
	// Summarize the reasons why users give a thumbs-down
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The IDs of the accessible reference files. You can specify up to 20 IDs.
	//
	// example:
	//
	// ["file-01"]
	ReferenceFileIds []*string `json:"referenceFileIds,omitempty" xml:"referenceFileIds,omitempty" type:"Repeated"`
	// The analysis scenario. Valid values:
	//
	// - GENERAL: general analysis. This is the default value.
	//
	// - FEEDBACK: thumbs-up and thumbs-down analysis
	//
	// - CREDIT: actual deduction analysis
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The ordered text and skill reference segments. You can specify up to 100 segments.
	//
	// example:
	//
	// [{"type":"text","content":"Summarize the reasons by position"}]
	Segments []*GetSessionScanTaskResponseBodyAnalysisSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The codes of the referenced skills. You can specify up to 20 codes, which must be consistent with the ordered reference segments.
	//
	// example:
	//
	// ["sales-report"]
	SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
	// The code of the skill to be analyzed. This field can be specified only for CREDIT analysis.
	//
	// example:
	//
	// sales-report
	TargetSkillCode *string `json:"targetSkillCode,omitempty" xml:"targetSkillCode,omitempty"`
}

func (s GetSessionScanTaskResponseBodyAnalysis) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyAnalysis) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetModelTier() *string {
	return s.ModelTier
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetPrompt() *string {
	return s.Prompt
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetReferenceFileIds() []*string {
	return s.ReferenceFileIds
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetScenario() *string {
	return s.Scenario
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetSegments() []*GetSessionScanTaskResponseBodyAnalysisSegments {
	return s.Segments
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetSkillCodes() []*string {
	return s.SkillCodes
}

func (s *GetSessionScanTaskResponseBodyAnalysis) GetTargetSkillCode() *string {
	return s.TargetSkillCode
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetModelTier(v string) *GetSessionScanTaskResponseBodyAnalysis {
	s.ModelTier = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetPrompt(v string) *GetSessionScanTaskResponseBodyAnalysis {
	s.Prompt = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetReferenceFileIds(v []*string) *GetSessionScanTaskResponseBodyAnalysis {
	s.ReferenceFileIds = v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetScenario(v string) *GetSessionScanTaskResponseBodyAnalysis {
	s.Scenario = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetSegments(v []*GetSessionScanTaskResponseBodyAnalysisSegments) *GetSessionScanTaskResponseBodyAnalysis {
	s.Segments = v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetSkillCodes(v []*string) *GetSessionScanTaskResponseBodyAnalysis {
	s.SkillCodes = v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) SetTargetSkillCode(v string) *GetSessionScanTaskResponseBodyAnalysis {
	s.TargetSkillCode = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysis) Validate() error {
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

type GetSessionScanTaskResponseBodyAnalysisSegments struct {
	// The text content. This field cannot be empty and can contain up to 20,000 characters.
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
	// The type of the reference segment. Valid values:
	//
	// - text: text
	//
	// - skill: skill
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetSessionScanTaskResponseBodyAnalysisSegments) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyAnalysisSegments) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) GetContent() *string {
	return s.Content
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) GetName() *string {
	return s.Name
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) GetSkillCode() *string {
	return s.SkillCode
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) GetType() *string {
	return s.Type
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) SetContent(v string) *GetSessionScanTaskResponseBodyAnalysisSegments {
	s.Content = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) SetName(v string) *GetSessionScanTaskResponseBodyAnalysisSegments {
	s.Name = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) SetSkillCode(v string) *GetSessionScanTaskResponseBodyAnalysisSegments {
	s.SkillCode = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) SetType(v string) *GetSessionScanTaskResponseBodyAnalysisSegments {
	s.Type = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyAnalysisSegments) Validate() error {
	return dara.Validate(s)
}

type GetSessionScanTaskResponseBodyFixedWindow struct {
	// The exclusive end time in ISO 8601 format with time zone.
	//
	// example:
	//
	// 2026-12-13T00:00:00Z
	End *string `json:"end,omitempty" xml:"end,omitempty"`
	// The inclusive start time in ISO 8601 format with time zone.
	//
	// example:
	//
	// 2026-12-12T00:00:00Z
	Start *string `json:"start,omitempty" xml:"start,omitempty"`
}

func (s GetSessionScanTaskResponseBodyFixedWindow) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyFixedWindow) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyFixedWindow) GetEnd() *string {
	return s.End
}

func (s *GetSessionScanTaskResponseBodyFixedWindow) GetStart() *string {
	return s.Start
}

func (s *GetSessionScanTaskResponseBodyFixedWindow) SetEnd(v string) *GetSessionScanTaskResponseBodyFixedWindow {
	s.End = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyFixedWindow) SetStart(v string) *GetSessionScanTaskResponseBodyFixedWindow {
	s.Start = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyFixedWindow) Validate() error {
	return dara.Validate(s)
}

type GetSessionScanTaskResponseBodySchedule struct {
	// The scheduling frequency. Valid values:
	//
	// - DAILY: every day
	//
	// - WEEKLY: every week
	//
	// example:
	//
	// WEEKLY
	Frequency *string `json:"frequency,omitempty" xml:"frequency,omitempty"`
	// The number of days to look back. Valid values: 1 to 30. The default value is 1 for daily plans and 7 for weekly plans.
	//
	// example:
	//
	// 7
	LookbackDays *int32 `json:"lookbackDays,omitempty" xml:"lookbackDays,omitempty"`
	// The runtime in UTC+8. The format is HH:mm.
	//
	// example:
	//
	// 09:00
	RunTime *string `json:"runTime,omitempty" xml:"runTime,omitempty"`
	// The scheduling time zone. The value is fixed to Asia/Shanghai.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// The day of the week. Valid values: 1 to 7, which represent Monday to Sunday. This field is required only for weekly plans.
	//
	// example:
	//
	// 1
	Weekday *int32 `json:"weekday,omitempty" xml:"weekday,omitempty"`
}

func (s GetSessionScanTaskResponseBodySchedule) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodySchedule) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodySchedule) GetFrequency() *string {
	return s.Frequency
}

func (s *GetSessionScanTaskResponseBodySchedule) GetLookbackDays() *int32 {
	return s.LookbackDays
}

func (s *GetSessionScanTaskResponseBodySchedule) GetRunTime() *string {
	return s.RunTime
}

func (s *GetSessionScanTaskResponseBodySchedule) GetTimezone() *string {
	return s.Timezone
}

func (s *GetSessionScanTaskResponseBodySchedule) GetWeekday() *int32 {
	return s.Weekday
}

func (s *GetSessionScanTaskResponseBodySchedule) SetFrequency(v string) *GetSessionScanTaskResponseBodySchedule {
	s.Frequency = &v
	return s
}

func (s *GetSessionScanTaskResponseBodySchedule) SetLookbackDays(v int32) *GetSessionScanTaskResponseBodySchedule {
	s.LookbackDays = &v
	return s
}

func (s *GetSessionScanTaskResponseBodySchedule) SetRunTime(v string) *GetSessionScanTaskResponseBodySchedule {
	s.RunTime = &v
	return s
}

func (s *GetSessionScanTaskResponseBodySchedule) SetTimezone(v string) *GetSessionScanTaskResponseBodySchedule {
	s.Timezone = &v
	return s
}

func (s *GetSessionScanTaskResponseBodySchedule) SetWeekday(v int32) *GetSessionScanTaskResponseBodySchedule {
	s.Weekday = &v
	return s
}

func (s *GetSessionScanTaskResponseBodySchedule) Validate() error {
	return dara.Validate(s)
}

type GetSessionScanTaskResponseBodyScope struct {
	// The workspace session scope. If this parameter is not specified, the workspace scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Group *GetSessionScanTaskResponseBodyScopeGroup `json:"group,omitempty" xml:"group,omitempty" type:"Struct"`
	// The personal session scope. If this parameter is not specified, the personal scope is disabled.
	//
	// example:
	//
	// {"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}
	Personal *GetSessionScanTaskResponseBodyScopePersonal `json:"personal,omitempty" xml:"personal,omitempty" type:"Struct"`
}

func (s GetSessionScanTaskResponseBodyScope) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyScope) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyScope) GetGroup() *GetSessionScanTaskResponseBodyScopeGroup {
	return s.Group
}

func (s *GetSessionScanTaskResponseBodyScope) GetPersonal() *GetSessionScanTaskResponseBodyScopePersonal {
	return s.Personal
}

func (s *GetSessionScanTaskResponseBodyScope) SetGroup(v *GetSessionScanTaskResponseBodyScopeGroup) *GetSessionScanTaskResponseBodyScope {
	s.Group = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScope) SetPersonal(v *GetSessionScanTaskResponseBodyScopePersonal) *GetSessionScanTaskResponseBodyScope {
	s.Personal = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScope) Validate() error {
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

type GetSessionScanTaskResponseBodyScopeGroup struct {
	// The conversation types. Valid values:
	//
	// - CHAT: regular conversation
	//
	// - SKILL: skill conversation
	//
	// - AUTOMATION: automation conversation
	//
	// If you leave this field empty, all conversation types are included.
	//
	// example:
	//
	// ["CHAT"]
	ConversationTypes []*string `json:"conversationTypes,omitempty" xml:"conversationTypes,omitempty" type:"Repeated"`
	// Specifies whether to enable the personal scope. Default value: false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The users who provide feedback for thumbs-up and thumbs-down analysis. You can specify up to 200 users. If you leave this field empty, all feedback users are included.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The initiator identifiers. If you leave this field empty, all initiators are included. This field is disabled for thumbs-up and thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s GetSessionScanTaskResponseBodyScopeGroup) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyScopeGroup) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) GetFeedbackUsers() []*GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers {
	return s.FeedbackUsers
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) GetInitiators() []*string {
	return s.Initiators
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) SetConversationTypes(v []*string) *GetSessionScanTaskResponseBodyScopeGroup {
	s.ConversationTypes = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) SetEnabled(v bool) *GetSessionScanTaskResponseBodyScopeGroup {
	s.Enabled = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) SetFeedbackUsers(v []*GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) *GetSessionScanTaskResponseBodyScopeGroup {
	s.FeedbackUsers = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) SetInitiators(v []*string) *GetSessionScanTaskResponseBodyScopeGroup {
	s.Initiators = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroup) Validate() error {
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

type GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers struct {
	// The feedback channel. Valid values:
	//
	// - PC: platform user
	//
	// - DINGTALK: DingTalk user
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The identifier of the feedback user within the channel.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) SetChannel(v string) *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) SetUserId(v string) *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopeGroupFeedbackUsers) Validate() error {
	return dara.Validate(s)
}

type GetSessionScanTaskResponseBodyScopePersonal struct {
	// The conversation types. Valid values:
	//
	// - CHAT: regular conversation
	//
	// - SKILL: skill conversation
	//
	// - AUTOMATION: automation conversation
	//
	// If you leave this field empty, all conversation types are included.
	//
	// example:
	//
	// ["CHAT"]
	ConversationTypes []*string `json:"conversationTypes,omitempty" xml:"conversationTypes,omitempty" type:"Repeated"`
	// Specifies whether to enable the personal scope. Default value: false.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The users who provide feedback for thumbs-up and thumbs-down analysis. You can specify up to 200 users. If you leave this field empty, all feedback users are included.
	//
	// example:
	//
	// [{"channel":"PC","userId":"123"}]
	FeedbackUsers []*GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers `json:"feedbackUsers,omitempty" xml:"feedbackUsers,omitempty" type:"Repeated"`
	// The initiator identifiers. If you leave this field empty, all initiators are included. This field is disabled for thumbs-up and thumbs-down analysis.
	//
	// example:
	//
	// ["123"]
	Initiators []*string `json:"initiators,omitempty" xml:"initiators,omitempty" type:"Repeated"`
}

func (s GetSessionScanTaskResponseBodyScopePersonal) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyScopePersonal) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) GetConversationTypes() []*string {
	return s.ConversationTypes
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) GetFeedbackUsers() []*GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers {
	return s.FeedbackUsers
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) GetInitiators() []*string {
	return s.Initiators
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) SetConversationTypes(v []*string) *GetSessionScanTaskResponseBodyScopePersonal {
	s.ConversationTypes = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) SetEnabled(v bool) *GetSessionScanTaskResponseBodyScopePersonal {
	s.Enabled = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) SetFeedbackUsers(v []*GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) *GetSessionScanTaskResponseBodyScopePersonal {
	s.FeedbackUsers = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) SetInitiators(v []*string) *GetSessionScanTaskResponseBodyScopePersonal {
	s.Initiators = v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonal) Validate() error {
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

type GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers struct {
	// The feedback channel. Valid values:
	//
	// - PC: platform user
	//
	// - DINGTALK: DingTalk user
	//
	// example:
	//
	// PC
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The identifier of the feedback user within the channel.
	//
	// example:
	//
	// 123
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) GoString() string {
	return s.String()
}

func (s *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) GetChannel() *string {
	return s.Channel
}

func (s *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) GetUserId() *string {
	return s.UserId
}

func (s *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) SetChannel(v string) *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers {
	s.Channel = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) SetUserId(v string) *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers {
	s.UserId = &v
	return s
}

func (s *GetSessionScanTaskResponseBodyScopePersonalFeedbackUsers) Validate() error {
	return dara.Validate(s)
}
