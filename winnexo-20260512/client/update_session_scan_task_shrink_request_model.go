// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionScanTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentsShrink(v string) *UpdateSessionScanTaskShrinkRequest
	GetAgentsShrink() *string
	SetAllPositions(v bool) *UpdateSessionScanTaskShrinkRequest
	GetAllPositions() *bool
	SetAnalysisShrink(v string) *UpdateSessionScanTaskShrinkRequest
	GetAnalysisShrink() *string
	SetAnalysisType(v string) *UpdateSessionScanTaskShrinkRequest
	GetAnalysisType() *string
	SetAppToken(v string) *UpdateSessionScanTaskShrinkRequest
	GetAppToken() *string
	SetConfirmScopeChange(v bool) *UpdateSessionScanTaskShrinkRequest
	GetConfirmScopeChange() *bool
	SetDefinitionId(v string) *UpdateSessionScanTaskShrinkRequest
	GetDefinitionId() *string
	SetExecutionMode(v string) *UpdateSessionScanTaskShrinkRequest
	GetExecutionMode() *string
	SetFixedWindowShrink(v string) *UpdateSessionScanTaskShrinkRequest
	GetFixedWindowShrink() *string
	SetGraphName(v string) *UpdateSessionScanTaskShrinkRequest
	GetGraphName() *string
	SetIncludeCollaboration(v bool) *UpdateSessionScanTaskShrinkRequest
	GetIncludeCollaboration() *bool
	SetMaxRetryCount(v int32) *UpdateSessionScanTaskShrinkRequest
	GetMaxRetryCount() *int32
	SetName(v string) *UpdateSessionScanTaskShrinkRequest
	GetName() *string
	SetOpsUserCode(v string) *UpdateSessionScanTaskShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateSessionScanTaskShrinkRequest
	GetOpsUserId() *string
	SetScopeShrink(v string) *UpdateSessionScanTaskShrinkRequest
	GetScopeShrink() *string
	SetTenantId(v string) *UpdateSessionScanTaskShrinkRequest
	GetTenantId() *string
	SetVersion(v int32) *UpdateSessionScanTaskShrinkRequest
	GetVersion() *int32
}

type UpdateSessionScanTaskShrinkRequest struct {
	// The technical names of the positions. If an empty array is passed, all positions are included by default.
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
	// The analysis configuration required for custom analysis. This parameter is disabled for semantic optimization.
	//
	// example:
	//
	// {"scenario":"FEEDBACK","prompt":"Summarize the reasons for user thumbs-down"}
	AnalysisShrink *string `json:"analysis,omitempty" xml:"analysis,omitempty"`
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
	ScopeShrink *string `json:"scope,omitempty" xml:"scope,omitempty"`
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

func (s UpdateSessionScanTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskShrinkRequest) GetAgentsShrink() *string {
	return s.AgentsShrink
}

func (s *UpdateSessionScanTaskShrinkRequest) GetAllPositions() *bool {
	return s.AllPositions
}

func (s *UpdateSessionScanTaskShrinkRequest) GetAnalysisShrink() *string {
	return s.AnalysisShrink
}

func (s *UpdateSessionScanTaskShrinkRequest) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *UpdateSessionScanTaskShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateSessionScanTaskShrinkRequest) GetConfirmScopeChange() *bool {
	return s.ConfirmScopeChange
}

func (s *UpdateSessionScanTaskShrinkRequest) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *UpdateSessionScanTaskShrinkRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *UpdateSessionScanTaskShrinkRequest) GetFixedWindowShrink() *string {
	return s.FixedWindowShrink
}

func (s *UpdateSessionScanTaskShrinkRequest) GetGraphName() *string {
	return s.GraphName
}

func (s *UpdateSessionScanTaskShrinkRequest) GetIncludeCollaboration() *bool {
	return s.IncludeCollaboration
}

func (s *UpdateSessionScanTaskShrinkRequest) GetMaxRetryCount() *int32 {
	return s.MaxRetryCount
}

func (s *UpdateSessionScanTaskShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateSessionScanTaskShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateSessionScanTaskShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateSessionScanTaskShrinkRequest) GetScopeShrink() *string {
	return s.ScopeShrink
}

func (s *UpdateSessionScanTaskShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateSessionScanTaskShrinkRequest) GetVersion() *int32 {
	return s.Version
}

func (s *UpdateSessionScanTaskShrinkRequest) SetAgentsShrink(v string) *UpdateSessionScanTaskShrinkRequest {
	s.AgentsShrink = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetAllPositions(v bool) *UpdateSessionScanTaskShrinkRequest {
	s.AllPositions = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetAnalysisShrink(v string) *UpdateSessionScanTaskShrinkRequest {
	s.AnalysisShrink = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetAnalysisType(v string) *UpdateSessionScanTaskShrinkRequest {
	s.AnalysisType = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetAppToken(v string) *UpdateSessionScanTaskShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetConfirmScopeChange(v bool) *UpdateSessionScanTaskShrinkRequest {
	s.ConfirmScopeChange = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetDefinitionId(v string) *UpdateSessionScanTaskShrinkRequest {
	s.DefinitionId = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetExecutionMode(v string) *UpdateSessionScanTaskShrinkRequest {
	s.ExecutionMode = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetFixedWindowShrink(v string) *UpdateSessionScanTaskShrinkRequest {
	s.FixedWindowShrink = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetGraphName(v string) *UpdateSessionScanTaskShrinkRequest {
	s.GraphName = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetIncludeCollaboration(v bool) *UpdateSessionScanTaskShrinkRequest {
	s.IncludeCollaboration = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetMaxRetryCount(v int32) *UpdateSessionScanTaskShrinkRequest {
	s.MaxRetryCount = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetName(v string) *UpdateSessionScanTaskShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetOpsUserCode(v string) *UpdateSessionScanTaskShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetOpsUserId(v string) *UpdateSessionScanTaskShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetScopeShrink(v string) *UpdateSessionScanTaskShrinkRequest {
	s.ScopeShrink = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetTenantId(v string) *UpdateSessionScanTaskShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) SetVersion(v int32) *UpdateSessionScanTaskShrinkRequest {
	s.Version = &v
	return s
}

func (s *UpdateSessionScanTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
