// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionRunEventStreamResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvent(v *GetSessionRunEventStreamResponseBodyEvent) *GetSessionRunEventStreamResponseBody
	GetEvent() *GetSessionRunEventStreamResponseBodyEvent
	SetProtocolVersion(v string) *GetSessionRunEventStreamResponseBody
	GetProtocolVersion() *string
	SetRequestId(v string) *GetSessionRunEventStreamResponseBody
	GetRequestId() *string
	SetRunId(v string) *GetSessionRunEventStreamResponseBody
	GetRunId() *string
	SetSequence(v string) *GetSessionRunEventStreamResponseBody
	GetSequence() *string
	SetSessionId(v string) *GetSessionRunEventStreamResponseBody
	GetSessionId() *string
	SetWorkspaceId(v string) *GetSessionRunEventStreamResponseBody
	GetWorkspaceId() *string
}

type GetSessionRunEventStreamResponseBody struct {
	// 按 type 读取条件字段。AG-UI 字段使用原生大小写。
	//
	// This parameter is required.
	Event *GetSessionRunEventStreamResponseBodyEvent `json:"Event,omitempty" xml:"Event,omitempty" type:"Struct"`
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

func (s GetSessionRunEventStreamResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBody) GetEvent() *GetSessionRunEventStreamResponseBodyEvent {
	return s.Event
}

func (s *GetSessionRunEventStreamResponseBody) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetSessionRunEventStreamResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionRunEventStreamResponseBody) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionRunEventStreamResponseBody) GetSequence() *string {
	return s.Sequence
}

func (s *GetSessionRunEventStreamResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionRunEventStreamResponseBody) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetSessionRunEventStreamResponseBody) SetEvent(v *GetSessionRunEventStreamResponseBodyEvent) *GetSessionRunEventStreamResponseBody {
	s.Event = v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetProtocolVersion(v string) *GetSessionRunEventStreamResponseBody {
	s.ProtocolVersion = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetRequestId(v string) *GetSessionRunEventStreamResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetRunId(v string) *GetSessionRunEventStreamResponseBody {
	s.RunId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetSequence(v string) *GetSessionRunEventStreamResponseBody {
	s.Sequence = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetSessionId(v string) *GetSessionRunEventStreamResponseBody {
	s.SessionId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) SetWorkspaceId(v string) *GetSessionRunEventStreamResponseBody {
	s.WorkspaceId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBody) Validate() error {
	if s.Event != nil {
		if err := s.Event.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionRunEventStreamResponseBodyEvent struct {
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
	Messages []*GetSessionRunEventStreamResponseBodyEventMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// CUSTOM 必填。ats.snapshot_required 要求用指定 RunId 调 GetSession 重建快照后续读。
	//
	// example:
	//
	// ats.snapshot_required
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// RUN_FINISHED 必填，表示本轮已结束。
	Outcome *GetSessionRunEventStreamResponseBodyEventOutcome `json:"outcome,omitempty" xml:"outcome,omitempty" type:"Struct"`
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
	Snapshot *GetSessionRunEventStreamResponseBodyEventSnapshot `json:"snapshot,omitempty" xml:"snapshot,omitempty" type:"Struct"`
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
	Value *GetSessionRunEventStreamResponseBodyEventValue `json:"value,omitempty" xml:"value,omitempty" type:"Struct"`
}

func (s GetSessionRunEventStreamResponseBodyEvent) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEvent) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetCode() *string {
	return s.Code
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetDelta() *string {
	return s.Delta
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetMessage() *string {
	return s.Message
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetMessageId() *string {
	return s.MessageId
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetMessages() []*GetSessionRunEventStreamResponseBodyEventMessages {
	return s.Messages
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetName() *string {
	return s.Name
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetOutcome() *GetSessionRunEventStreamResponseBodyEventOutcome {
	return s.Outcome
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetRole() *string {
	return s.Role
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetSnapshot() *GetSessionRunEventStreamResponseBodyEventSnapshot {
	return s.Snapshot
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetStepName() *string {
	return s.StepName
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetThreadId() *string {
	return s.ThreadId
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetType() *string {
	return s.Type
}

func (s *GetSessionRunEventStreamResponseBodyEvent) GetValue() *GetSessionRunEventStreamResponseBodyEventValue {
	return s.Value
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetCode(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Code = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetDelta(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Delta = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetMessage(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Message = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetMessageId(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.MessageId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetMessages(v []*GetSessionRunEventStreamResponseBodyEventMessages) *GetSessionRunEventStreamResponseBodyEvent {
	s.Messages = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetName(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Name = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetOutcome(v *GetSessionRunEventStreamResponseBodyEventOutcome) *GetSessionRunEventStreamResponseBodyEvent {
	s.Outcome = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetProtocolVersion(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.ProtocolVersion = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetRole(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Role = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetRunId(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.RunId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetSnapshot(v *GetSessionRunEventStreamResponseBodyEventSnapshot) *GetSessionRunEventStreamResponseBodyEvent {
	s.Snapshot = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetStepName(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.StepName = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetThreadId(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.ThreadId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetType(v string) *GetSessionRunEventStreamResponseBodyEvent {
	s.Type = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) SetValue(v *GetSessionRunEventStreamResponseBodyEventValue) *GetSessionRunEventStreamResponseBodyEvent {
	s.Value = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEvent) Validate() error {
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

type GetSessionRunEventStreamResponseBodyEventMessages struct {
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
	Metadata *GetSessionRunEventStreamResponseBodyEventMessagesMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Struct"`
	// 角色。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
}

func (s GetSessionRunEventStreamResponseBodyEventMessages) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventMessages) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) GetContent() *string {
	return s.Content
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) GetId() *string {
	return s.Id
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) GetMetadata() *GetSessionRunEventStreamResponseBodyEventMessagesMetadata {
	return s.Metadata
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) GetRole() *string {
	return s.Role
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) SetContent(v string) *GetSessionRunEventStreamResponseBodyEventMessages {
	s.Content = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) SetId(v string) *GetSessionRunEventStreamResponseBodyEventMessages {
	s.Id = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) SetMetadata(v *GetSessionRunEventStreamResponseBodyEventMessagesMetadata) *GetSessionRunEventStreamResponseBodyEventMessages {
	s.Metadata = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) SetRole(v string) *GetSessionRunEventStreamResponseBodyEventMessages {
	s.Role = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessages) Validate() error {
	if s.Metadata != nil {
		if err := s.Metadata.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionRunEventStreamResponseBodyEventMessagesMetadata struct {
	// 按 inputId 关联这条补充的处理状态。
	RuntimeInput *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput `json:"runtimeInput,omitempty" xml:"runtimeInput,omitempty" type:"Struct"`
}

func (s GetSessionRunEventStreamResponseBodyEventMessagesMetadata) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventMessagesMetadata) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadata) GetRuntimeInput() *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput {
	return s.RuntimeInput
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadata) SetRuntimeInput(v *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) *GetSessionRunEventStreamResponseBodyEventMessagesMetadata {
	s.RuntimeInput = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadata) Validate() error {
	if s.RuntimeInput != nil {
		if err := s.RuntimeInput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput struct {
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

func (s GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) GetInputId() *string {
	return s.InputId
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) GetOrdinal() *int64 {
	return s.Ordinal
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) GetReply() *string {
	return s.Reply
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) GetStatus() *string {
	return s.Status
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) SetInputId(v string) *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput {
	s.InputId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) SetOrdinal(v int64) *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput {
	s.Ordinal = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) SetReply(v string) *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput {
	s.Reply = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) SetStatus(v string) *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput {
	s.Status = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventMessagesMetadataRuntimeInput) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventOutcome struct {
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetSessionRunEventStreamResponseBodyEventOutcome) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventOutcome) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventOutcome) GetType() *string {
	return s.Type
}

func (s *GetSessionRunEventStreamResponseBodyEventOutcome) SetType(v string) *GetSessionRunEventStreamResponseBodyEventOutcome {
	s.Type = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventOutcome) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventSnapshot struct {
	// 待处理中断。
	PendingInterrupt *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt `json:"PendingInterrupt,omitempty" xml:"PendingInterrupt,omitempty" type:"Struct"`
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshot) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshot) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshot) GetPendingInterrupt() *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	return s.PendingInterrupt
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshot) SetPendingInterrupt(v *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) *GetSessionRunEventStreamResponseBodyEventSnapshot {
	s.PendingInterrupt = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshot) Validate() error {
	if s.PendingInterrupt != nil {
		if err := s.PendingInterrupt.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt struct {
	// AnswerSchema 为领域提供的 JSON Schema。原样读取自定义属性名和值，用于验证 resolved 时的 Payload。
	//
	// This parameter is required.
	AnswerSchema map[string]interface{} `json:"AnswerSchema,omitempty" xml:"AnswerSchema,omitempty"`
	// 本次执行确认需要核对的授权范围。
	AuthorizationScope *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope `json:"AuthorizationScope,omitempty" xml:"AuthorizationScope,omitempty" type:"Struct"`
	// 本次待办绑定的业务测试任务。使用 Id 读取 GetTestingTask。
	BusinessTaskRef *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef `json:"BusinessTaskRef,omitempty" xml:"BusinessTaskRef,omitempty" type:"Struct"`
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
	ExecutionStrategy *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy `json:"ExecutionStrategy,omitempty" xml:"ExecutionStrategy,omitempty" type:"Struct"`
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
	TargetTaskRef *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef `json:"TargetTaskRef,omitempty" xml:"TargetTaskRef,omitempty" type:"Struct"`
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetAnswerSchema() map[string]interface{} {
	return s.AnswerSchema
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetAuthorizationScope() *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	return s.AuthorizationScope
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetBusinessTaskRef() *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	return s.BusinessTaskRef
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetDecisionKind() *string {
	return s.DecisionKind
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetDescription() *string {
	return s.Description
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetExecutionStrategy() *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	return s.ExecutionStrategy
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetInterruptId() *string {
	return s.InterruptId
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetScopeDigest() *string {
	return s.ScopeDigest
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetScopeRevision() *int64 {
	return s.ScopeRevision
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) GetTargetTaskRef() *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	return s.TargetTaskRef
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetAnswerSchema(v map[string]interface{}) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.AnswerSchema = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetAuthorizationScope(v *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.AuthorizationScope = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetBusinessTaskRef(v *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.BusinessTaskRef = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetDecisionKind(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.DecisionKind = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetDescription(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.Description = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetExecutionStrategy(v *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.ExecutionStrategy = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetExpiresAt(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.ExpiresAt = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetInterruptId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.InterruptId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetPlanRevision(v int64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.PlanRevision = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetScopeDigest(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.ScopeDigest = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetScopeRevision(v int64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.ScopeRevision = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) SetTargetTaskRef(v *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt {
	s.TargetTaskRef = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterrupt) Validate() error {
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

type GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope struct {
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

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetActions() []*string {
	return s.Actions
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetEnvironment() *string {
	return s.Environment
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetModificationAssets() []*string {
	return s.ModificationAssets
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetRoundCount() *int64 {
	return s.RoundCount
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetScopeTemplateDigest() *string {
	return s.ScopeTemplateDigest
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) GetTargetId() *string {
	return s.TargetId
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetActions(v []*string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.Actions = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetEnvironment(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.Environment = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetModificationAssets(v []*string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.ModificationAssets = v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetRoundCount(v int64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.RoundCount = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetScopeTemplateDigest(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.ScopeTemplateDigest = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) SetTargetId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope {
	s.TargetId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptAuthorizationScope) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef struct {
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

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetPlanRevision(v int64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.PlanRevision = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) SetType(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptBusinessTaskRef) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy struct {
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

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GetCaseConcurrency() *int64 {
	return s.CaseConcurrency
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) GetTimeoutSeconds() *float64 {
	return s.TimeoutSeconds
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) SetCaseConcurrency(v int64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	s.CaseConcurrency = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) SetTimeoutSeconds(v float64) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptExecutionStrategy) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef struct {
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

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetBusinessTaskId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetSessionId(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.SessionId = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) SetType(v string) *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventSnapshotPendingInterruptTargetTaskRef) Validate() error {
	return dara.Validate(s)
}

type GetSessionRunEventStreamResponseBodyEventValue struct {
	// 获取有界快照的 Action。
	//
	// example:
	//
	// GetSession
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
}

func (s GetSessionRunEventStreamResponseBodyEventValue) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponseBodyEventValue) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponseBodyEventValue) GetAction() *string {
	return s.Action
}

func (s *GetSessionRunEventStreamResponseBodyEventValue) SetAction(v string) *GetSessionRunEventStreamResponseBodyEventValue {
	s.Action = &v
	return s
}

func (s *GetSessionRunEventStreamResponseBodyEventValue) Validate() error {
	return dara.Validate(s)
}
