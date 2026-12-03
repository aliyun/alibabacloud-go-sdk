// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestingTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetTestingTaskResponseBodyData) *GetTestingTaskResponseBody
	GetData() *GetTestingTaskResponseBodyData
	SetRequestId(v string) *GetTestingTaskResponseBody
	GetRequestId() *string
}

type GetTestingTaskResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetTestingTaskResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetTestingTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponseBody) GetData() *GetTestingTaskResponseBodyData {
	return s.Data
}

func (s *GetTestingTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTestingTaskResponseBody) SetData(v *GetTestingTaskResponseBodyData) *GetTestingTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetTestingTaskResponseBody) SetRequestId(v string) *GetTestingTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTestingTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestingTaskResponseBodyData struct {
	// 执行完成后清理阶段的状态。
	//
	// example:
	//
	// PENDING
	CleanupStatus *string `json:"CleanupStatus,omitempty" xml:"CleanupStatus,omitempty"`
	// 对话 ID。
	//
	// example:
	//
	// f82b63b0-3703-54e8-9fde-1b967ef09b8e
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// 创建时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// 执行结果评估阶段的状态。
	//
	// example:
	//
	// PENDING
	EvaluationStatus *string `json:"EvaluationStatus,omitempty" xml:"EvaluationStatus,omitempty"`
	// 测试执行阶段的状态。
	//
	// example:
	//
	// RUNNING
	ExecutionStatus *string `json:"ExecutionStatus,omitempty" xml:"ExecutionStatus,omitempty"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 阶段。
	//
	// This parameter is required.
	//
	// example:
	//
	// EXECUTE
	Phase *string `json:"Phase,omitempty" xml:"Phase,omitempty"`
	// 准备错误。
	PreparationError map[string]interface{} `json:"PreparationError,omitempty" xml:"PreparationError,omitempty"`
	// 准备状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	PreparationStatus *string `json:"PreparationStatus,omitempty" xml:"PreparationStatus,omitempty"`
	// 就绪范围。
	ReadyScope *GetTestingTaskResponseBodyDataReadyScope `json:"ReadyScope,omitempty" xml:"ReadyScope,omitempty" type:"Struct"`
	// 报告引用列表。
	//
	// This parameter is required.
	ReportRefs []*GetTestingTaskResponseBodyDataReportRefs `json:"ReportRefs,omitempty" xml:"ReportRefs,omitempty" type:"Repeated"`
	// 要求的输入列表。
	RequiredInputs []map[string]interface{} `json:"RequiredInputs,omitempty" xml:"RequiredInputs,omitempty" type:"Repeated"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 目标 ID。
	//
	// example:
	//
	// a762c545-b02d-49e1-8ec7-5f820703b030
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// 任务 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// f627f57a-8eda-5120-aa65-a5548a5e21f1
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// 更新时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// 判定。
	//
	// This parameter is required.
	//
	// example:
	//
	// PASS
	Verdict *string `json:"Verdict,omitempty" xml:"Verdict,omitempty"`
}

func (s GetTestingTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponseBodyData) GetCleanupStatus() *string {
	return s.CleanupStatus
}

func (s *GetTestingTaskResponseBodyData) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetTestingTaskResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetTestingTaskResponseBodyData) GetEvaluationStatus() *string {
	return s.EvaluationStatus
}

func (s *GetTestingTaskResponseBodyData) GetExecutionStatus() *string {
	return s.ExecutionStatus
}

func (s *GetTestingTaskResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetTestingTaskResponseBodyData) GetPhase() *string {
	return s.Phase
}

func (s *GetTestingTaskResponseBodyData) GetPreparationError() map[string]interface{} {
	return s.PreparationError
}

func (s *GetTestingTaskResponseBodyData) GetPreparationStatus() *string {
	return s.PreparationStatus
}

func (s *GetTestingTaskResponseBodyData) GetReadyScope() *GetTestingTaskResponseBodyDataReadyScope {
	return s.ReadyScope
}

func (s *GetTestingTaskResponseBodyData) GetReportRefs() []*GetTestingTaskResponseBodyDataReportRefs {
	return s.ReportRefs
}

func (s *GetTestingTaskResponseBodyData) GetRequiredInputs() []map[string]interface{} {
	return s.RequiredInputs
}

func (s *GetTestingTaskResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestingTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetTestingTaskResponseBodyData) GetTargetId() *string {
	return s.TargetId
}

func (s *GetTestingTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetTestingTaskResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetTestingTaskResponseBodyData) GetVerdict() *string {
	return s.Verdict
}

func (s *GetTestingTaskResponseBodyData) SetCleanupStatus(v string) *GetTestingTaskResponseBodyData {
	s.CleanupStatus = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetConversationId(v string) *GetTestingTaskResponseBodyData {
	s.ConversationId = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetCreatedAt(v string) *GetTestingTaskResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetEvaluationStatus(v string) *GetTestingTaskResponseBodyData {
	s.EvaluationStatus = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetExecutionStatus(v string) *GetTestingTaskResponseBodyData {
	s.ExecutionStatus = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetName(v string) *GetTestingTaskResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetPhase(v string) *GetTestingTaskResponseBodyData {
	s.Phase = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetPreparationError(v map[string]interface{}) *GetTestingTaskResponseBodyData {
	s.PreparationError = v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetPreparationStatus(v string) *GetTestingTaskResponseBodyData {
	s.PreparationStatus = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetReadyScope(v *GetTestingTaskResponseBodyDataReadyScope) *GetTestingTaskResponseBodyData {
	s.ReadyScope = v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetReportRefs(v []*GetTestingTaskResponseBodyDataReportRefs) *GetTestingTaskResponseBodyData {
	s.ReportRefs = v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetRequiredInputs(v []map[string]interface{}) *GetTestingTaskResponseBodyData {
	s.RequiredInputs = v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetRevision(v int64) *GetTestingTaskResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetStatus(v string) *GetTestingTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetTargetId(v string) *GetTestingTaskResponseBodyData {
	s.TargetId = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetTaskId(v string) *GetTestingTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetUpdatedAt(v string) *GetTestingTaskResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) SetVerdict(v string) *GetTestingTaskResponseBodyData {
	s.Verdict = &v
	return s
}

func (s *GetTestingTaskResponseBodyData) Validate() error {
	if s.ReadyScope != nil {
		if err := s.ReadyScope.Validate(); err != nil {
			return err
		}
	}
	if s.ReportRefs != nil {
		for _, item := range s.ReportRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTestingTaskResponseBodyDataReadyScope struct {
	// 轮 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// cc072db3-afe0-5850-9dc4-b56223c28a20
	RoundId *string `json:"RoundId,omitempty" xml:"RoundId,omitempty"`
	// 范围摘要值。
	//
	// This parameter is required.
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	ScopeDigest *string `json:"ScopeDigest,omitempty" xml:"ScopeDigest,omitempty"`
	// 范围修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ScopeRevision *int64 `json:"ScopeRevision,omitempty" xml:"ScopeRevision,omitempty"`
}

func (s GetTestingTaskResponseBodyDataReadyScope) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponseBodyDataReadyScope) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponseBodyDataReadyScope) GetRoundId() *string {
	return s.RoundId
}

func (s *GetTestingTaskResponseBodyDataReadyScope) GetScopeDigest() *string {
	return s.ScopeDigest
}

func (s *GetTestingTaskResponseBodyDataReadyScope) GetScopeRevision() *int64 {
	return s.ScopeRevision
}

func (s *GetTestingTaskResponseBodyDataReadyScope) SetRoundId(v string) *GetTestingTaskResponseBodyDataReadyScope {
	s.RoundId = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReadyScope) SetScopeDigest(v string) *GetTestingTaskResponseBodyDataReadyScope {
	s.ScopeDigest = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReadyScope) SetScopeRevision(v int64) *GetTestingTaskResponseBodyDataReadyScope {
	s.ScopeRevision = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReadyScope) Validate() error {
	return dara.Validate(s)
}

type GetTestingTaskResponseBodyDataReportRefs struct {
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 该报告是否为当前计划的任务级主报告。
	//
	// This parameter is required.
	IsPrimary *bool `json:"IsPrimary,omitempty" xml:"IsPrimary,omitempty"`
	// 报告所属的业务计划版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PlanRevision *int64 `json:"PlanRevision,omitempty" xml:"PlanRevision,omitempty"`
	// 报告 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// dd16db5f-5870-5714-ba84-04815d924c4b
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 任务引用。
	//
	// This parameter is required.
	TaskRef *GetTestingTaskResponseBodyDataReportRefsTaskRef `json:"TaskRef,omitempty" xml:"TaskRef,omitempty" type:"Struct"`
}

func (s GetTestingTaskResponseBodyDataReportRefs) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponseBodyDataReportRefs) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetDigest() *string {
	return s.Digest
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetIsPrimary() *bool {
	return s.IsPrimary
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetReportId() *string {
	return s.ReportId
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestingTaskResponseBodyDataReportRefs) GetTaskRef() *GetTestingTaskResponseBodyDataReportRefsTaskRef {
	return s.TaskRef
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetDigest(v string) *GetTestingTaskResponseBodyDataReportRefs {
	s.Digest = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetIsPrimary(v bool) *GetTestingTaskResponseBodyDataReportRefs {
	s.IsPrimary = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetPlanRevision(v int64) *GetTestingTaskResponseBodyDataReportRefs {
	s.PlanRevision = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetReportId(v string) *GetTestingTaskResponseBodyDataReportRefs {
	s.ReportId = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetRevision(v int64) *GetTestingTaskResponseBodyDataReportRefs {
	s.Revision = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) SetTaskRef(v *GetTestingTaskResponseBodyDataReportRefsTaskRef) *GetTestingTaskResponseBodyDataReportRefs {
	s.TaskRef = v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefs) Validate() error {
	if s.TaskRef != nil {
		if err := s.TaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestingTaskResponseBodyDataReportRefsTaskRef struct {
	// 业务任务 ID。
	//
	// example:
	//
	// 63921e09-38ec-515f-b50f-7c914f1f10e0
	BusinessTaskId *string `json:"BusinessTaskId,omitempty" xml:"BusinessTaskId,omitempty"`
	// 对话 ID。
	//
	// example:
	//
	// f82b63b0-3703-54e8-9fde-1b967ef09b8e
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// testing_task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetTestingTaskResponseBodyDataReportRefsTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestingTaskResponseBodyDataReportRefsTaskRef) GoString() string {
	return s.String()
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) GetId() *string {
	return s.Id
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) GetType() *string {
	return s.Type
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) SetBusinessTaskId(v string) *GetTestingTaskResponseBodyDataReportRefsTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) SetConversationId(v string) *GetTestingTaskResponseBodyDataReportRefsTaskRef {
	s.ConversationId = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) SetId(v string) *GetTestingTaskResponseBodyDataReportRefsTaskRef {
	s.Id = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) SetType(v string) *GetTestingTaskResponseBodyDataReportRefsTaskRef {
	s.Type = &v
	return s
}

func (s *GetTestingTaskResponseBodyDataReportRefsTaskRef) Validate() error {
	return dara.Validate(s)
}
