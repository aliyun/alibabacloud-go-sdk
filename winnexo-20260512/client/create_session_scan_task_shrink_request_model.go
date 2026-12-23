// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentsShrink(v string) *CreateSessionScanTaskShrinkRequest
	GetAgentsShrink() *string
	SetAllPositions(v bool) *CreateSessionScanTaskShrinkRequest
	GetAllPositions() *bool
	SetAnalysisShrink(v string) *CreateSessionScanTaskShrinkRequest
	GetAnalysisShrink() *string
	SetAnalysisType(v string) *CreateSessionScanTaskShrinkRequest
	GetAnalysisType() *string
	SetAppToken(v string) *CreateSessionScanTaskShrinkRequest
	GetAppToken() *string
	SetExecutionMode(v string) *CreateSessionScanTaskShrinkRequest
	GetExecutionMode() *string
	SetFixedWindowShrink(v string) *CreateSessionScanTaskShrinkRequest
	GetFixedWindowShrink() *string
	SetGraphName(v string) *CreateSessionScanTaskShrinkRequest
	GetGraphName() *string
	SetIncludeCollaboration(v bool) *CreateSessionScanTaskShrinkRequest
	GetIncludeCollaboration() *bool
	SetMaxRetryCount(v int32) *CreateSessionScanTaskShrinkRequest
	GetMaxRetryCount() *int32
	SetName(v string) *CreateSessionScanTaskShrinkRequest
	GetName() *string
	SetOpsUserCode(v string) *CreateSessionScanTaskShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateSessionScanTaskShrinkRequest
	GetOpsUserId() *string
	SetRequestKey(v string) *CreateSessionScanTaskShrinkRequest
	GetRequestKey() *string
	SetScheduleShrink(v string) *CreateSessionScanTaskShrinkRequest
	GetScheduleShrink() *string
	SetScopeShrink(v string) *CreateSessionScanTaskShrinkRequest
	GetScopeShrink() *string
	SetStartImmediately(v bool) *CreateSessionScanTaskShrinkRequest
	GetStartImmediately() *bool
	SetTenantId(v string) *CreateSessionScanTaskShrinkRequest
	GetTenantId() *string
}

type CreateSessionScanTaskShrinkRequest struct {
	// The technical names of the positions. An empty array indicates no restrictions on positions.
	//
	// example:
	//
	// ["sales"]
	AgentsShrink *string `json:"agents,omitempty" xml:"agents,omitempty"`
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
	AnalysisShrink *string `json:"analysis,omitempty" xml:"analysis,omitempty"`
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
	FixedWindowShrink *string `json:"fixedWindow,omitempty" xml:"fixedWindow,omitempty"`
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
	ScheduleShrink *string `json:"schedule,omitempty" xml:"schedule,omitempty"`
	// The session scope. The union of personal and workspace scopes. At least one scope must be enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"personal":{"enabled":true,"feedbackUsers":[{"channel":"PC","userId":"123"}]}}
	ScopeShrink *string `json:"scope,omitempty" xml:"scope,omitempty"`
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

func (s CreateSessionScanTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskShrinkRequest) GetAgentsShrink() *string {
	return s.AgentsShrink
}

func (s *CreateSessionScanTaskShrinkRequest) GetAllPositions() *bool {
	return s.AllPositions
}

func (s *CreateSessionScanTaskShrinkRequest) GetAnalysisShrink() *string {
	return s.AnalysisShrink
}

func (s *CreateSessionScanTaskShrinkRequest) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *CreateSessionScanTaskShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateSessionScanTaskShrinkRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *CreateSessionScanTaskShrinkRequest) GetFixedWindowShrink() *string {
	return s.FixedWindowShrink
}

func (s *CreateSessionScanTaskShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *CreateSessionScanTaskShrinkRequest) GetIncludeCollaboration() *bool {
	return s.IncludeCollaboration
}

func (s *CreateSessionScanTaskShrinkRequest) GetMaxRetryCount() *int32 {
	return s.MaxRetryCount
}

func (s *CreateSessionScanTaskShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateSessionScanTaskShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateSessionScanTaskShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateSessionScanTaskShrinkRequest) GetRequestKey() *string {
	return s.RequestKey
}

func (s *CreateSessionScanTaskShrinkRequest) GetScheduleShrink() *string {
	return s.ScheduleShrink
}

func (s *CreateSessionScanTaskShrinkRequest) GetScopeShrink() *string {
	return s.ScopeShrink
}

func (s *CreateSessionScanTaskShrinkRequest) GetStartImmediately() *bool {
	return s.StartImmediately
}

func (s *CreateSessionScanTaskShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateSessionScanTaskShrinkRequest) SetAgentsShrink(v string) *CreateSessionScanTaskShrinkRequest {
	s.AgentsShrink = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetAllPositions(v bool) *CreateSessionScanTaskShrinkRequest {
	s.AllPositions = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetAnalysisShrink(v string) *CreateSessionScanTaskShrinkRequest {
	s.AnalysisShrink = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetAnalysisType(v string) *CreateSessionScanTaskShrinkRequest {
	s.AnalysisType = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetAppToken(v string) *CreateSessionScanTaskShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetExecutionMode(v string) *CreateSessionScanTaskShrinkRequest {
	s.ExecutionMode = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetFixedWindowShrink(v string) *CreateSessionScanTaskShrinkRequest {
	s.FixedWindowShrink = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetGraphName(v string) *CreateSessionScanTaskShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetIncludeCollaboration(v bool) *CreateSessionScanTaskShrinkRequest {
	s.IncludeCollaboration = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetMaxRetryCount(v int32) *CreateSessionScanTaskShrinkRequest {
	s.MaxRetryCount = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetName(v string) *CreateSessionScanTaskShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetOpsUserCode(v string) *CreateSessionScanTaskShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetOpsUserId(v string) *CreateSessionScanTaskShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetRequestKey(v string) *CreateSessionScanTaskShrinkRequest {
	s.RequestKey = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetScheduleShrink(v string) *CreateSessionScanTaskShrinkRequest {
	s.ScheduleShrink = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetScopeShrink(v string) *CreateSessionScanTaskShrinkRequest {
	s.ScopeShrink = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetStartImmediately(v bool) *CreateSessionScanTaskShrinkRequest {
	s.StartImmediately = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) SetTenantId(v string) *CreateSessionScanTaskShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateSessionScanTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
