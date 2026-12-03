// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartSessionRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvent(v *StartSessionRunResponseBodyEvent) *StartSessionRunResponseBody
	GetEvent() *StartSessionRunResponseBodyEvent
	SetProtocolVersion(v string) *StartSessionRunResponseBody
	GetProtocolVersion() *string
	SetRequestId(v string) *StartSessionRunResponseBody
	GetRequestId() *string
	SetRunId(v string) *StartSessionRunResponseBody
	GetRunId() *string
	SetSequence(v string) *StartSessionRunResponseBody
	GetSequence() *string
	SetSessionId(v string) *StartSessionRunResponseBody
	GetSessionId() *string
	SetWorkspaceId(v string) *StartSessionRunResponseBody
	GetWorkspaceId() *string
}

type StartSessionRunResponseBody struct {
	// 按 type 读取条件字段。AG-UI 字段使用原生大小写。
	//
	// This parameter is required.
	Event *StartSessionRunResponseBodyEvent `json:"Event,omitempty" xml:"Event,omitempty" type:"Struct"`
	// 协议版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.0
	ProtocolVersion *string `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 运行 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// 与 SSE id 相同的持久化会话事件序号（十进制字符串），过滤后允许跳号。心跳没有 Sequence。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Sequence *string `json:"Sequence,omitempty" xml:"Sequence,omitempty"`
	// 会话 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s StartSessionRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBody) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBody) GetEvent() *StartSessionRunResponseBodyEvent {
	return s.Event
}

func (s *StartSessionRunResponseBody) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *StartSessionRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartSessionRunResponseBody) GetRunId() *string {
	return s.RunId
}

func (s *StartSessionRunResponseBody) GetSequence() *string {
	return s.Sequence
}

func (s *StartSessionRunResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *StartSessionRunResponseBody) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *StartSessionRunResponseBody) SetEvent(v *StartSessionRunResponseBodyEvent) *StartSessionRunResponseBody {
	s.Event = v
	return s
}

func (s *StartSessionRunResponseBody) SetProtocolVersion(v string) *StartSessionRunResponseBody {
	s.ProtocolVersion = &v
	return s
}

func (s *StartSessionRunResponseBody) SetRequestId(v string) *StartSessionRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartSessionRunResponseBody) SetRunId(v string) *StartSessionRunResponseBody {
	s.RunId = &v
	return s
}

func (s *StartSessionRunResponseBody) SetSequence(v string) *StartSessionRunResponseBody {
	s.Sequence = &v
	return s
}

func (s *StartSessionRunResponseBody) SetSessionId(v string) *StartSessionRunResponseBody {
	s.SessionId = &v
	return s
}

func (s *StartSessionRunResponseBody) SetWorkspaceId(v string) *StartSessionRunResponseBody {
	s.WorkspaceId = &v
	return s
}

func (s *StartSessionRunResponseBody) Validate() error {
	if s.Event != nil {
		if err := s.Event.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEvent struct {
	// RUN_ERROR 必填，本轮失败的错误码。
	//
	// example:
	//
	// ResourceNotFound
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// TEXT_MESSAGE_CONTENT 必填。按顺序把本段文本追加到相同 messageId。
	//
	// example:
	//
	// 开始执行
	Delta *string `json:"delta,omitempty" xml:"delta,omitempty"`
	// RUN_ERROR 必填，给调用方展示的错误信息。
	//
	// example:
	//
	// 登录用例已完成
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// TEXT_MESSAGE_START、TEXT_MESSAGE_CONTENT、TEXT_MESSAGE_END 必填。不透明字符串。
	//
	// example:
	//
	// 7a048d11-7db9-51e0-ae5d-2014369051d6
	MessageId *string `json:"messageId,omitempty" xml:"messageId,omitempty"`
	// MESSAGES_SNAPSHOT 必填，按顺序用以下消息替换本地消息。
	Messages []*StartSessionRunResponseBodyEventMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// CUSTOM 必填。ats.snapshot_required 要求用指定 RunId 调 GetSession 重建快照后续读。
	//
	// example:
	//
	// ats.snapshot_required
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// RUN_FINISHED 必填，表示本轮已结束。
	Outcome *StartSessionRunResponseBodyEventOutcome `json:"outcome,omitempty" xml:"outcome,omitempty" type:"Struct"`
	// RUN_STARTED 使用的 AG-UI 协议版本。
	//
	// example:
	//
	// 1.0
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// TEXT_MESSAGE_START 必填，助手消息为 assistant。
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// RUN_STARTED 和 RUN_FINISHED 必填，等于外层 RunId。
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// STATE_SNAPSHOT 必填。存在待确认事项时读取 PendingInterrupt。
	Snapshot *StartSessionRunResponseBodyEventSnapshot `json:"snapshot,omitempty" xml:"snapshot,omitempty" type:"Struct"`
	// STEP_STARTED 和 STEP_FINISHED 必填，标识对应步骤。
	//
	// example:
	//
	// 验证登录
	StepName *string `json:"stepName,omitempty" xml:"stepName,omitempty"`
	// RUN_STARTED 和 RUN_FINISHED 必填，等于外层 SessionId。
	//
	// example:
	//
	// 7922d0a1-17cc-581e-b11f-b4158aa5602e
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// AG-UI 事件类型，区分大小写。下列字段按事件类型出现。
	//
	// This parameter is required.
	//
	// example:
	//
	// RUN_STARTED
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// CUSTOM 的可选恢复提示。
	Value *StartSessionRunResponseBodyEventValue `json:"value,omitempty" xml:"value,omitempty" type:"Struct"`
}

func (s StartSessionRunResponseBodyEvent) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEvent) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEvent) GetCode() *string {
	return s.Code
}

func (s *StartSessionRunResponseBodyEvent) GetDelta() *string {
	return s.Delta
}

func (s *StartSessionRunResponseBodyEvent) GetMessage() *string {
	return s.Message
}

func (s *StartSessionRunResponseBodyEvent) GetMessageId() *string {
	return s.MessageId
}

func (s *StartSessionRunResponseBodyEvent) GetMessages() []*StartSessionRunResponseBodyEventMessages {
	return s.Messages
}

func (s *StartSessionRunResponseBodyEvent) GetName() *string {
	return s.Name
}

func (s *StartSessionRunResponseBodyEvent) GetOutcome() *StartSessionRunResponseBodyEventOutcome {
	return s.Outcome
}

func (s *StartSessionRunResponseBodyEvent) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *StartSessionRunResponseBodyEvent) GetRole() *string {
	return s.Role
}

func (s *StartSessionRunResponseBodyEvent) GetRunId() *string {
	return s.RunId
}

func (s *StartSessionRunResponseBodyEvent) GetSnapshot() *StartSessionRunResponseBodyEventSnapshot {
	return s.Snapshot
}

func (s *StartSessionRunResponseBodyEvent) GetStepName() *string {
	return s.StepName
}

func (s *StartSessionRunResponseBodyEvent) GetThreadId() *string {
	return s.ThreadId
}

func (s *StartSessionRunResponseBodyEvent) GetType() *string {
	return s.Type
}

func (s *StartSessionRunResponseBodyEvent) GetValue() *StartSessionRunResponseBodyEventValue {
	return s.Value
}

func (s *StartSessionRunResponseBodyEvent) SetCode(v string) *StartSessionRunResponseBodyEvent {
	s.Code = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetDelta(v string) *StartSessionRunResponseBodyEvent {
	s.Delta = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetMessage(v string) *StartSessionRunResponseBodyEvent {
	s.Message = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetMessageId(v string) *StartSessionRunResponseBodyEvent {
	s.MessageId = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetMessages(v []*StartSessionRunResponseBodyEventMessages) *StartSessionRunResponseBodyEvent {
	s.Messages = v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetName(v string) *StartSessionRunResponseBodyEvent {
	s.Name = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetOutcome(v *StartSessionRunResponseBodyEventOutcome) *StartSessionRunResponseBodyEvent {
	s.Outcome = v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetProtocolVersion(v string) *StartSessionRunResponseBodyEvent {
	s.ProtocolVersion = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetRole(v string) *StartSessionRunResponseBodyEvent {
	s.Role = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetRunId(v string) *StartSessionRunResponseBodyEvent {
	s.RunId = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetSnapshot(v *StartSessionRunResponseBodyEventSnapshot) *StartSessionRunResponseBodyEvent {
	s.Snapshot = v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetStepName(v string) *StartSessionRunResponseBodyEvent {
	s.StepName = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetThreadId(v string) *StartSessionRunResponseBodyEvent {
	s.ThreadId = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetType(v string) *StartSessionRunResponseBodyEvent {
	s.Type = &v
	return s
}

func (s *StartSessionRunResponseBodyEvent) SetValue(v *StartSessionRunResponseBodyEventValue) *StartSessionRunResponseBodyEvent {
	s.Value = v
	return s
}

func (s *StartSessionRunResponseBodyEvent) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Outcome != nil {
		if err := s.Outcome.Validate(); err != nil {
			return err
		}
	}
	if s.Snapshot != nil {
		if err := s.Snapshot.Validate(); err != nil {
			return err
		}
	}
	if s.Value != nil {
		if err := s.Value.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEventMessages struct {
	// 内容。
	//
	// This parameter is required.
	//
	// example:
	//
	// 验证登录流程
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 不透明消息标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 补充输入的公开处理状态。
	Metadata *StartSessionRunResponseBodyEventMessagesMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// 角色。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s StartSessionRunResponseBodyEventMessages) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventMessages) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventMessages) GetContent() *string {
	return s.Content
}

func (s *StartSessionRunResponseBodyEventMessages) GetId() *string {
	return s.Id
}

func (s *StartSessionRunResponseBodyEventMessages) GetMetadata() *StartSessionRunResponseBodyEventMessagesMetadata {
	return s.Metadata
}

func (s *StartSessionRunResponseBodyEventMessages) GetRole() *string {
	return s.Role
}

func (s *StartSessionRunResponseBodyEventMessages) SetContent(v string) *StartSessionRunResponseBodyEventMessages {
	s.Content = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessages) SetId(v string) *StartSessionRunResponseBodyEventMessages {
	s.Id = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessages) SetMetadata(v *StartSessionRunResponseBodyEventMessagesMetadata) *StartSessionRunResponseBodyEventMessages {
	s.Metadata = v
	return s
}

func (s *StartSessionRunResponseBodyEventMessages) SetRole(v string) *StartSessionRunResponseBodyEventMessages {
	s.Role = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessages) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEventMessagesMetadata struct {
	// 按 inputId 关联这条补充的处理状态。
	RuntimeInput *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput `json:"runtimeInput,omitempty" xml:"runtimeInput,omitempty" type:"Struct"`
}

func (s StartSessionRunResponseBodyEventMessagesMetadata) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventMessagesMetadata) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventMessagesMetadata) GetRuntimeInput() *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput {
	return s.RuntimeInput
}

func (s *StartSessionRunResponseBodyEventMessagesMetadata) SetRuntimeInput(v *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) *StartSessionRunResponseBodyEventMessagesMetadata {
	s.RuntimeInput = v
	return s
}

func (s *StartSessionRunResponseBodyEventMessagesMetadata) Validate() error {
	if s.RuntimeInput != nil {
		if err := s.RuntimeInput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput struct {
	// 调用方提交的补充输入标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3be6bfba-66b0-524a-8e02-c5a88f5b71dc
	InputId *string `json:"inputId,omitempty" xml:"inputId,omitempty"`
	// 该输入在目标轮内的受理顺序，从 1 开始。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Ordinal *int64 `json:"ordinal,omitempty" xml:"ordinal,omitempty"`
	// 服务端提供的处理说明，有值时返回。
	//
	// example:
	//
	// 继续执行
	Reply *string `json:"reply,omitempty" xml:"reply,omitempty"`
	// 这条补充输入的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) GetInputId() *string {
	return s.InputId
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) GetOrdinal() *int64 {
	return s.Ordinal
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) GetReply() *string {
	return s.Reply
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) GetStatus() *string {
	return s.Status
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) SetInputId(v string) *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput {
	s.InputId = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) SetOrdinal(v int64) *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput {
	s.Ordinal = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) SetReply(v string) *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput {
	s.Reply = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) SetStatus(v string) *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput {
	s.Status = &v
	return s
}

func (s *StartSessionRunResponseBodyEventMessagesMetadataRuntimeInput) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventOutcome struct {
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s StartSessionRunResponseBodyEventOutcome) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventOutcome) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventOutcome) GetType() *string {
	return s.Type
}

func (s *StartSessionRunResponseBodyEventOutcome) SetType(v string) *StartSessionRunResponseBodyEventOutcome {
	s.Type = &v
	return s
}

func (s *StartSessionRunResponseBodyEventOutcome) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventSnapshot struct {
	// 待处理中断。
	PendingInterrupt *StartSessionRunResponseBodyEventSnapshotPendingInterrupt `json:"PendingInterrupt,omitempty" xml:"PendingInterrupt,omitempty" type:"Struct"`
}

func (s StartSessionRunResponseBodyEventSnapshot) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshot) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshot) GetPendingInterrupt() *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	return s.PendingInterrupt
}

func (s *StartSessionRunResponseBodyEventSnapshot) SetPendingInterrupt(v *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) *StartSessionRunResponseBodyEventSnapshot {
	s.PendingInterrupt = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshot) Validate() error {
	if s.PendingInterrupt != nil {
		if err := s.PendingInterrupt.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEventSnapshotPendingInterrupt struct {
	// AnswerSchema 为领域提供的 JSON Schema。原样读取自定义属性名和值，用于验证 resolved 时的 Payload。
	//
	// This parameter is required.
	AnswerSchema map[string]interface{} `json:"AnswerSchema,omitempty" xml:"AnswerSchema,omitempty"`
	// 本次执行确认需要核对的授权范围。
	AuthorizationScope *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope `json:"AuthorizationScope,omitempty" xml:"AuthorizationScope,omitempty" type:"Struct"`
	// 本次待办绑定的业务测试任务。使用 Id 读取 GetTestingTask。
	BusinessTaskRef *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef `json:"BusinessTaskRef,omitempty" xml:"BusinessTaskRef,omitempty" type:"Struct"`
	// 决策类别。
	//
	// This parameter is required.
	//
	// example:
	//
	// confirm
	DecisionKind *string `json:"DecisionKind,omitempty" xml:"DecisionKind,omitempty"`
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 本次执行确认采用的默认策略。
	ExecutionStrategy *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy `json:"ExecutionStrategy,omitempty" xml:"ExecutionStrategy,omitempty" type:"Struct"`
	// 过期时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-12T00:00:00Z
	ExpiresAt *string `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// 中断 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 13d81395-d3b1-5966-828e-a579284fe723
	InterruptId *string `json:"InterruptId,omitempty" xml:"InterruptId,omitempty"`
	// 本次待办绑定的业务计划版本。可与报告引用的 PlanRevision 匹配。
	//
	// example:
	//
	// 1
	PlanRevision *int64 `json:"PlanRevision,omitempty" xml:"PlanRevision,omitempty"`
	// 范围摘要值。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	ScopeDigest *string `json:"ScopeDigest,omitempty" xml:"ScopeDigest,omitempty"`
	// 范围修订版本。
	//
	// example:
	//
	// 1
	ScopeRevision *int64 `json:"ScopeRevision,omitempty" xml:"ScopeRevision,omitempty"`
	// 目标任务引用。
	//
	// This parameter is required.
	TargetTaskRef *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef `json:"TargetTaskRef,omitempty" xml:"TargetTaskRef,omitempty" type:"Struct"`
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterrupt) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetAnswerSchema() map[string]interface{} {
	return s.AnswerSchema
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetAuthorizationScope() *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	return s.AuthorizationScope
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetBusinessTaskRef() *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	return s.BusinessTaskRef
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetDecisionKind() *string {
	return s.DecisionKind
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetDescription() *string {
	return s.Description
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetExecutionStrategy() *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	return s.ExecutionStrategy
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetInterruptId() *string {
	return s.InterruptId
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetScopeDigest() *string {
	return s.ScopeDigest
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetScopeRevision() *int64 {
	return s.ScopeRevision
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) GetTargetTaskRef() *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	return s.TargetTaskRef
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetAnswerSchema(v map[string]interface{}) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.AnswerSchema = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetAuthorizationScope(v *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.AuthorizationScope = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetBusinessTaskRef(v *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.BusinessTaskRef = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetDecisionKind(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.DecisionKind = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetDescription(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.Description = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetExecutionStrategy(v *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.ExecutionStrategy = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetExpiresAt(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.ExpiresAt = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetInterruptId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.InterruptId = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetPlanRevision(v int64) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.PlanRevision = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetScopeDigest(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.ScopeDigest = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetScopeRevision(v int64) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.ScopeRevision = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) SetTargetTaskRef(v *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) *StartSessionRunResponseBodyEventSnapshotPendingInterrupt {
	s.TargetTaskRef = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterrupt) Validate() error {
	if s.AuthorizationScope != nil {
		if err := s.AuthorizationScope.Validate(); err != nil {
			return err
		}
	}
	if s.BusinessTaskRef != nil {
		if err := s.BusinessTaskRef.Validate(); err != nil {
			return err
		}
	}
	if s.ExecutionStrategy != nil {
		if err := s.ExecutionStrategy.Validate(); err != nil {
			return err
		}
	}
	if s.TargetTaskRef != nil {
		if err := s.TargetTaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope struct {
	// 本次请求执行的动作。
	//
	// This parameter is required.
	Actions []*string `json:"Actions,omitempty" xml:"Actions,omitempty" type:"Repeated"`
	// 执行所用环境。
	//
	// This parameter is required.
	//
	// example:
	//
	// staging
	Environment *string `json:"Environment,omitempty" xml:"Environment,omitempty"`
	// 允许修改的资产标识，可为空数组。
	//
	// This parameter is required.
	ModificationAssets []*string `json:"ModificationAssets,omitempty" xml:"ModificationAssets,omitempty" type:"Repeated"`
	// 模板授权覆盖的轮数，有值时返回。
	//
	// example:
	//
	// 1
	RoundCount *int64 `json:"RoundCount,omitempty" xml:"RoundCount,omitempty"`
	// 授权范围模板摘要，有值时返回。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	ScopeTemplateDigest *string `json:"ScopeTemplateDigest,omitempty" xml:"ScopeTemplateDigest,omitempty"`
	// 被授权的目标标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// a762c545-b02d-49e1-8ec7-5f820703b030
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetActions() []*string {
	return s.Actions
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetEnvironment() *string {
	return s.Environment
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetModificationAssets() []*string {
	return s.ModificationAssets
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetRoundCount() *int64 {
	return s.RoundCount
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetScopeTemplateDigest() *string {
	return s.ScopeTemplateDigest
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetTargetId() *string {
	return s.TargetId
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetActions(v []*string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.Actions = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetEnvironment(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.Environment = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetModificationAssets(v []*string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.ModificationAssets = v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetRoundCount(v int64) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.RoundCount = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetScopeTemplateDigest(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.ScopeTemplateDigest = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetTargetId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.TargetId = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptAuthorizationScope) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef struct {
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 该业务任务在本次绑定时的计划版本，有持久化版本时返回。
	//
	// example:
	//
	// 1
	PlanRevision *int64 `json:"PlanRevision,omitempty" xml:"PlanRevision,omitempty"`
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// testing_task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetId() *string {
	return s.Id
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetType() *string {
	return s.Type
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.Id = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetPlanRevision(v int64) *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.PlanRevision = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetType(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.Type = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy struct {
	// 并行用例数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	CaseConcurrency *int64 `json:"CaseConcurrency,omitempty" xml:"CaseConcurrency,omitempty"`
	// 执行超时，单位为秒，可含小数且必须大于零。
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	TimeoutSeconds *float64 `json:"TimeoutSeconds,omitempty" xml:"TimeoutSeconds,omitempty"`
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GetCaseConcurrency() *int64 {
	return s.CaseConcurrency
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GetTimeoutSeconds() *float64 {
	return s.TimeoutSeconds
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) SetCaseConcurrency(v int64) *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	s.CaseConcurrency = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) SetTimeoutSeconds(v float64) *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	s.TimeoutSeconds = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptExecutionStrategy) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef struct {
	// 业务任务 ID。
	//
	// example:
	//
	// 63921e09-38ec-515f-b50f-7c914f1f10e0
	BusinessTaskId *string `json:"BusinessTaskId,omitempty" xml:"BusinessTaskId,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 会话 ID。
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// conversation_task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetId() *string {
	return s.Id
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetType() *string {
	return s.Type
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetBusinessTaskId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.Id = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetSessionId(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.SessionId = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetType(v string) *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.Type = &v
	return s
}

func (s *StartSessionRunResponseBodyEventSnapshotPendingInterruptTargetTaskRef) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunResponseBodyEventValue struct {
	// 获取有界快照的 Action。
	//
	// example:
	//
	// GetSession
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
}

func (s StartSessionRunResponseBodyEventValue) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponseBodyEventValue) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponseBodyEventValue) GetAction() *string {
	return s.Action
}

func (s *StartSessionRunResponseBodyEventValue) SetAction(v string) *StartSessionRunResponseBodyEventValue {
	s.Action = &v
	return s
}

func (s *StartSessionRunResponseBodyEventValue) Validate() error {
	return dara.Validate(s)
}
