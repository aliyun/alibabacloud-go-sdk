// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetSessionResponseBodyData) *GetSessionResponseBody
	GetData() *GetSessionResponseBodyData
	SetRequestId(v string) *GetSessionResponseBody
	GetRequestId() *string
}

type GetSessionResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBody) GetData() *GetSessionResponseBodyData {
	return s.Data
}

func (s *GetSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionResponseBody) SetData(v *GetSessionResponseBodyData) *GetSessionResponseBody {
	s.Data = v
	return s
}

func (s *GetSessionResponseBody) SetRequestId(v string) *GetSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionResponseBodyData struct {
	// 活跃运行 ID。
	//
	// example:
	//
	// bdcda07b-ec15-5ca6-9326-4a5e61cdf194
	ActiveRunId *string `json:"ActiveRunId,omitempty" xml:"ActiveRunId,omitempty"`
	// 是否归档。
	//
	// This parameter is required.
	Archived *bool `json:"Archived,omitempty" xml:"Archived,omitempty"`
	// 会话归档时间。仅在已归档且有时间记录时返回。
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	ArchivedAt *string `json:"ArchivedAt,omitempty" xml:"ArchivedAt,omitempty"`
	// 当前对象或工作空间支持的操作能力。
	//
	// This parameter is required.
	Capabilities *GetSessionResponseBodyDataCapabilities `json:"Capabilities,omitempty" xml:"Capabilities,omitempty" type:"Struct"`
	// 创建时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 当前会话水位。重建指定轮快照后使用 RequestedRun.LastSequence 续流。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	LastSequence *string `json:"LastSequence,omitempty" xml:"LastSequence,omitempty"`
	// 最新运行 ID。
	//
	// example:
	//
	// ae8679b3-1e19-5c9d-8a66-759a44e8e3c7
	LatestRunId *string `json:"LatestRunId,omitempty" xml:"LatestRunId,omitempty"`
	// 当前生命周期版本标签。归档或删除前原样回传，保留标签内的引号。
	//
	// This parameter is required.
	//
	// example:
	//
	// "lifecycle-1"
	LifecycleETag *string `json:"LifecycleETag,omitempty" xml:"LifecycleETag,omitempty"`
	// 从旧到新排列的近期消息。空会话返回空数组。
	//
	// This parameter is required.
	Messages []*GetSessionResponseBodyDataMessages `json:"Messages,omitempty" xml:"Messages,omitempty" type:"Repeated"`
	// 会话的新任务使用的模型档位。无法确定时省略。
	//
	// example:
	//
	// fast
	ModelTier *string `json:"ModelTier,omitempty" xml:"ModelTier,omitempty"`
	// HasMore 为 true 时返回。在同一会话或相同列表筛选条件下原样续页。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// 待处理中断。
	PendingInterrupt *GetSessionResponseBodyDataPendingInterrupt `json:"PendingInterrupt,omitempty" xml:"PendingInterrupt,omitempty" type:"Struct"`
	// 请求的运行。
	RequestedRun *GetSessionResponseBodyDataRequestedRun `json:"RequestedRun,omitempty" xml:"RequestedRun,omitempty" type:"Struct"`
	// 资源引用列表。
	//
	// This parameter is required.
	ResourceRefs *GetSessionResponseBodyDataResourceRefs `json:"ResourceRefs,omitempty" xml:"ResourceRefs,omitempty" type:"Struct"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 会话 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 任务列表。
	//
	// This parameter is required.
	Tasks []*GetSessionResponseBodyDataTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Repeated"`
	// 会话的新任务使用的思考选项。无法确定时省略。
	//
	// example:
	//
	// default
	ThinkingOption *string `json:"ThinkingOption,omitempty" xml:"ThinkingOption,omitempty"`
	// 标题。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// 更新时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s GetSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyData) GetActiveRunId() *string {
	return s.ActiveRunId
}

func (s *GetSessionResponseBodyData) GetArchived() *bool {
	return s.Archived
}

func (s *GetSessionResponseBodyData) GetArchivedAt() *string {
	return s.ArchivedAt
}

func (s *GetSessionResponseBodyData) GetCapabilities() *GetSessionResponseBodyDataCapabilities {
	return s.Capabilities
}

func (s *GetSessionResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetSessionResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *GetSessionResponseBodyData) GetLastSequence() *string {
	return s.LastSequence
}

func (s *GetSessionResponseBodyData) GetLatestRunId() *string {
	return s.LatestRunId
}

func (s *GetSessionResponseBodyData) GetLifecycleETag() *string {
	return s.LifecycleETag
}

func (s *GetSessionResponseBodyData) GetMessages() []*GetSessionResponseBodyDataMessages {
	return s.Messages
}

func (s *GetSessionResponseBodyData) GetModelTier() *string {
	return s.ModelTier
}

func (s *GetSessionResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *GetSessionResponseBodyData) GetPendingInterrupt() *GetSessionResponseBodyDataPendingInterrupt {
	return s.PendingInterrupt
}

func (s *GetSessionResponseBodyData) GetRequestedRun() *GetSessionResponseBodyDataRequestedRun {
	return s.RequestedRun
}

func (s *GetSessionResponseBodyData) GetResourceRefs() *GetSessionResponseBodyDataResourceRefs {
	return s.ResourceRefs
}

func (s *GetSessionResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionResponseBodyData) GetTasks() []*GetSessionResponseBodyDataTasks {
	return s.Tasks
}

func (s *GetSessionResponseBodyData) GetThinkingOption() *string {
	return s.ThinkingOption
}

func (s *GetSessionResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *GetSessionResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetSessionResponseBodyData) SetActiveRunId(v string) *GetSessionResponseBodyData {
	s.ActiveRunId = &v
	return s
}

func (s *GetSessionResponseBodyData) SetArchived(v bool) *GetSessionResponseBodyData {
	s.Archived = &v
	return s
}

func (s *GetSessionResponseBodyData) SetArchivedAt(v string) *GetSessionResponseBodyData {
	s.ArchivedAt = &v
	return s
}

func (s *GetSessionResponseBodyData) SetCapabilities(v *GetSessionResponseBodyDataCapabilities) *GetSessionResponseBodyData {
	s.Capabilities = v
	return s
}

func (s *GetSessionResponseBodyData) SetCreatedAt(v string) *GetSessionResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetSessionResponseBodyData) SetHasMore(v bool) *GetSessionResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *GetSessionResponseBodyData) SetLastSequence(v string) *GetSessionResponseBodyData {
	s.LastSequence = &v
	return s
}

func (s *GetSessionResponseBodyData) SetLatestRunId(v string) *GetSessionResponseBodyData {
	s.LatestRunId = &v
	return s
}

func (s *GetSessionResponseBodyData) SetLifecycleETag(v string) *GetSessionResponseBodyData {
	s.LifecycleETag = &v
	return s
}

func (s *GetSessionResponseBodyData) SetMessages(v []*GetSessionResponseBodyDataMessages) *GetSessionResponseBodyData {
	s.Messages = v
	return s
}

func (s *GetSessionResponseBodyData) SetModelTier(v string) *GetSessionResponseBodyData {
	s.ModelTier = &v
	return s
}

func (s *GetSessionResponseBodyData) SetNextToken(v string) *GetSessionResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *GetSessionResponseBodyData) SetPendingInterrupt(v *GetSessionResponseBodyDataPendingInterrupt) *GetSessionResponseBodyData {
	s.PendingInterrupt = v
	return s
}

func (s *GetSessionResponseBodyData) SetRequestedRun(v *GetSessionResponseBodyDataRequestedRun) *GetSessionResponseBodyData {
	s.RequestedRun = v
	return s
}

func (s *GetSessionResponseBodyData) SetResourceRefs(v *GetSessionResponseBodyDataResourceRefs) *GetSessionResponseBodyData {
	s.ResourceRefs = v
	return s
}

func (s *GetSessionResponseBodyData) SetRevision(v int64) *GetSessionResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetSessionResponseBodyData) SetSessionId(v string) *GetSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *GetSessionResponseBodyData) SetTasks(v []*GetSessionResponseBodyDataTasks) *GetSessionResponseBodyData {
	s.Tasks = v
	return s
}

func (s *GetSessionResponseBodyData) SetThinkingOption(v string) *GetSessionResponseBodyData {
	s.ThinkingOption = &v
	return s
}

func (s *GetSessionResponseBodyData) SetTitle(v string) *GetSessionResponseBodyData {
	s.Title = &v
	return s
}

func (s *GetSessionResponseBodyData) SetUpdatedAt(v string) *GetSessionResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetSessionResponseBodyData) Validate() error {
	if s.Capabilities != nil {
		if err := s.Capabilities.Validate(); err != nil {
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
	if s.PendingInterrupt != nil {
		if err := s.PendingInterrupt.Validate(); err != nil {
			return err
		}
	}
	if s.RequestedRun != nil {
		if err := s.RequestedRun.Validate(); err != nil {
			return err
		}
	}
	if s.ResourceRefs != nil {
		if err := s.ResourceRefs.Validate(); err != nil {
			return err
		}
	}
	if s.Tasks != nil {
		for _, item := range s.Tasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataCapabilities struct {
	// 操作列表。
	//
	// This parameter is required.
	Actions []*string `json:"Actions,omitempty" xml:"Actions,omitempty" type:"Repeated"`
	// 对象类型列表。
	ObjectTypes []*GetSessionResponseBodyDataCapabilitiesObjectTypes `json:"ObjectTypes,omitempty" xml:"ObjectTypes,omitempty" type:"Repeated"`
	// 协议版本。
	//
	// example:
	//
	// 1.0
	ProtocolVersion *string `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	// 运行时输入版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RuntimeInputVersion *int64 `json:"RuntimeInputVersion,omitempty" xml:"RuntimeInputVersion,omitempty"`
	// 是否支持事件恢复。
	//
	// This parameter is required.
	SupportsEventResume *bool `json:"SupportsEventResume,omitempty" xml:"SupportsEventResume,omitempty"`
	// 上传用途列表。
	UploadPurposes []*string `json:"UploadPurposes,omitempty" xml:"UploadPurposes,omitempty" type:"Repeated"`
}

func (s GetSessionResponseBodyDataCapabilities) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataCapabilities) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataCapabilities) GetActions() []*string {
	return s.Actions
}

func (s *GetSessionResponseBodyDataCapabilities) GetObjectTypes() []*GetSessionResponseBodyDataCapabilitiesObjectTypes {
	return s.ObjectTypes
}

func (s *GetSessionResponseBodyDataCapabilities) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetSessionResponseBodyDataCapabilities) GetRuntimeInputVersion() *int64 {
	return s.RuntimeInputVersion
}

func (s *GetSessionResponseBodyDataCapabilities) GetSupportsEventResume() *bool {
	return s.SupportsEventResume
}

func (s *GetSessionResponseBodyDataCapabilities) GetUploadPurposes() []*string {
	return s.UploadPurposes
}

func (s *GetSessionResponseBodyDataCapabilities) SetActions(v []*string) *GetSessionResponseBodyDataCapabilities {
	s.Actions = v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) SetObjectTypes(v []*GetSessionResponseBodyDataCapabilitiesObjectTypes) *GetSessionResponseBodyDataCapabilities {
	s.ObjectTypes = v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) SetProtocolVersion(v string) *GetSessionResponseBodyDataCapabilities {
	s.ProtocolVersion = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) SetRuntimeInputVersion(v int64) *GetSessionResponseBodyDataCapabilities {
	s.RuntimeInputVersion = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) SetSupportsEventResume(v bool) *GetSessionResponseBodyDataCapabilities {
	s.SupportsEventResume = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) SetUploadPurposes(v []*string) *GetSessionResponseBodyDataCapabilities {
	s.UploadPurposes = v
	return s
}

func (s *GetSessionResponseBodyDataCapabilities) Validate() error {
	if s.ObjectTypes != nil {
		for _, item := range s.ObjectTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataCapabilitiesObjectTypes struct {
	// 测试对象所属类型，用于区分 Web 应用、服务、智能体或技能。
	//
	// This parameter is required.
	//
	// example:
	//
	// web_app
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 是否支持基于该对象生成测试用例。
	//
	// This parameter is required.
	SupportsCaseGeneration *bool `json:"SupportsCaseGeneration,omitempty" xml:"SupportsCaseGeneration,omitempty"`
	// 是否支持通过对话发起测试。
	//
	// This parameter is required.
	SupportsConversationTesting *bool `json:"SupportsConversationTesting,omitempty" xml:"SupportsConversationTesting,omitempty"`
	// 是否支持使用结构化测试任务。
	//
	// This parameter is required.
	SupportsStructuredTesting *bool `json:"SupportsStructuredTesting,omitempty" xml:"SupportsStructuredTesting,omitempty"`
}

func (s GetSessionResponseBodyDataCapabilitiesObjectTypes) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataCapabilitiesObjectTypes) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) GetSupportsCaseGeneration() *bool {
	return s.SupportsCaseGeneration
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) GetSupportsConversationTesting() *bool {
	return s.SupportsConversationTesting
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) GetSupportsStructuredTesting() *bool {
	return s.SupportsStructuredTesting
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) SetObjectType(v string) *GetSessionResponseBodyDataCapabilitiesObjectTypes {
	s.ObjectType = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) SetSupportsCaseGeneration(v bool) *GetSessionResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsCaseGeneration = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) SetSupportsConversationTesting(v bool) *GetSessionResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsConversationTesting = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) SetSupportsStructuredTesting(v bool) *GetSessionResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsStructuredTesting = &v
	return s
}

func (s *GetSessionResponseBodyDataCapabilitiesObjectTypes) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataMessages struct {
	// 创建时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// 不透明字符串。适用于用户及服务端分配的助手消息标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 7a048d11-7db9-51e0-ae5d-2014369051d6
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// 角色。
	//
	// This parameter is required.
	//
	// example:
	//
	// user
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// 运行 ID。
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// 仅补充输入消息携带，状态变化时按 InputId 更新对应消息。
	RuntimeInput *GetSessionResponseBodyDataMessagesRuntimeInput `json:"RuntimeInput,omitempty" xml:"RuntimeInput,omitempty" type:"Struct"`
	// 文本。
	//
	// example:
	//
	// 验证登录是否成功
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s GetSessionResponseBodyDataMessages) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataMessages) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataMessages) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetSessionResponseBodyDataMessages) GetMessageId() *string {
	return s.MessageId
}

func (s *GetSessionResponseBodyDataMessages) GetRole() *string {
	return s.Role
}

func (s *GetSessionResponseBodyDataMessages) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionResponseBodyDataMessages) GetRuntimeInput() *GetSessionResponseBodyDataMessagesRuntimeInput {
	return s.RuntimeInput
}

func (s *GetSessionResponseBodyDataMessages) GetText() *string {
	return s.Text
}

func (s *GetSessionResponseBodyDataMessages) SetCreatedAt(v string) *GetSessionResponseBodyDataMessages {
	s.CreatedAt = &v
	return s
}

func (s *GetSessionResponseBodyDataMessages) SetMessageId(v string) *GetSessionResponseBodyDataMessages {
	s.MessageId = &v
	return s
}

func (s *GetSessionResponseBodyDataMessages) SetRole(v string) *GetSessionResponseBodyDataMessages {
	s.Role = &v
	return s
}

func (s *GetSessionResponseBodyDataMessages) SetRunId(v string) *GetSessionResponseBodyDataMessages {
	s.RunId = &v
	return s
}

func (s *GetSessionResponseBodyDataMessages) SetRuntimeInput(v *GetSessionResponseBodyDataMessagesRuntimeInput) *GetSessionResponseBodyDataMessages {
	s.RuntimeInput = v
	return s
}

func (s *GetSessionResponseBodyDataMessages) SetText(v string) *GetSessionResponseBodyDataMessages {
	s.Text = &v
	return s
}

func (s *GetSessionResponseBodyDataMessages) Validate() error {
	if s.RuntimeInput != nil {
		if err := s.RuntimeInput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionResponseBodyDataMessagesRuntimeInput struct {
	// 调用方提交的补充输入标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3be6bfba-66b0-524a-8e02-c5a88f5b71dc
	InputId *string `json:"InputId,omitempty" xml:"InputId,omitempty"`
	// 该输入在目标轮内的受理顺序，从 1 开始。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Ordinal *int64 `json:"Ordinal,omitempty" xml:"Ordinal,omitempty"`
	// 服务端提供的处理说明，有值时返回。
	//
	// example:
	//
	// 继续执行
	Reply *string `json:"Reply,omitempty" xml:"Reply,omitempty"`
	// 这条补充输入的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetSessionResponseBodyDataMessagesRuntimeInput) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataMessagesRuntimeInput) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) GetInputId() *string {
	return s.InputId
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) GetOrdinal() *int64 {
	return s.Ordinal
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) GetReply() *string {
	return s.Reply
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) GetStatus() *string {
	return s.Status
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) SetInputId(v string) *GetSessionResponseBodyDataMessagesRuntimeInput {
	s.InputId = &v
	return s
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) SetOrdinal(v int64) *GetSessionResponseBodyDataMessagesRuntimeInput {
	s.Ordinal = &v
	return s
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) SetReply(v string) *GetSessionResponseBodyDataMessagesRuntimeInput {
	s.Reply = &v
	return s
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) SetStatus(v string) *GetSessionResponseBodyDataMessagesRuntimeInput {
	s.Status = &v
	return s
}

func (s *GetSessionResponseBodyDataMessagesRuntimeInput) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataPendingInterrupt struct {
	// AnswerSchema 为领域提供的 JSON Schema。原样读取自定义属性名和值，用于验证 resolved 时的 Payload。
	//
	// This parameter is required.
	AnswerSchema map[string]interface{} `json:"AnswerSchema,omitempty" xml:"AnswerSchema,omitempty"`
	// 本次执行确认需要核对的授权范围。
	AuthorizationScope *GetSessionResponseBodyDataPendingInterruptAuthorizationScope `json:"AuthorizationScope,omitempty" xml:"AuthorizationScope,omitempty" type:"Struct"`
	// 本次待办绑定的业务测试任务。使用 Id 读取 GetTestingTask。
	BusinessTaskRef *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef `json:"BusinessTaskRef,omitempty" xml:"BusinessTaskRef,omitempty" type:"Struct"`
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
	ExecutionStrategy *GetSessionResponseBodyDataPendingInterruptExecutionStrategy `json:"ExecutionStrategy,omitempty" xml:"ExecutionStrategy,omitempty" type:"Struct"`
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
	TargetTaskRef *GetSessionResponseBodyDataPendingInterruptTargetTaskRef `json:"TargetTaskRef,omitempty" xml:"TargetTaskRef,omitempty" type:"Struct"`
}

func (s GetSessionResponseBodyDataPendingInterrupt) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataPendingInterrupt) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetAnswerSchema() map[string]interface{} {
	return s.AnswerSchema
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetAuthorizationScope() *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	return s.AuthorizationScope
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetBusinessTaskRef() *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef {
	return s.BusinessTaskRef
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetDecisionKind() *string {
	return s.DecisionKind
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetDescription() *string {
	return s.Description
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetExecutionStrategy() *GetSessionResponseBodyDataPendingInterruptExecutionStrategy {
	return s.ExecutionStrategy
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetInterruptId() *string {
	return s.InterruptId
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetScopeDigest() *string {
	return s.ScopeDigest
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetScopeRevision() *int64 {
	return s.ScopeRevision
}

func (s *GetSessionResponseBodyDataPendingInterrupt) GetTargetTaskRef() *GetSessionResponseBodyDataPendingInterruptTargetTaskRef {
	return s.TargetTaskRef
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetAnswerSchema(v map[string]interface{}) *GetSessionResponseBodyDataPendingInterrupt {
	s.AnswerSchema = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetAuthorizationScope(v *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) *GetSessionResponseBodyDataPendingInterrupt {
	s.AuthorizationScope = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetBusinessTaskRef(v *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) *GetSessionResponseBodyDataPendingInterrupt {
	s.BusinessTaskRef = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetDecisionKind(v string) *GetSessionResponseBodyDataPendingInterrupt {
	s.DecisionKind = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetDescription(v string) *GetSessionResponseBodyDataPendingInterrupt {
	s.Description = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetExecutionStrategy(v *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) *GetSessionResponseBodyDataPendingInterrupt {
	s.ExecutionStrategy = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetExpiresAt(v string) *GetSessionResponseBodyDataPendingInterrupt {
	s.ExpiresAt = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetInterruptId(v string) *GetSessionResponseBodyDataPendingInterrupt {
	s.InterruptId = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetPlanRevision(v int64) *GetSessionResponseBodyDataPendingInterrupt {
	s.PlanRevision = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetScopeDigest(v string) *GetSessionResponseBodyDataPendingInterrupt {
	s.ScopeDigest = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetScopeRevision(v int64) *GetSessionResponseBodyDataPendingInterrupt {
	s.ScopeRevision = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) SetTargetTaskRef(v *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) *GetSessionResponseBodyDataPendingInterrupt {
	s.TargetTaskRef = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterrupt) Validate() error {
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

type GetSessionResponseBodyDataPendingInterruptAuthorizationScope struct {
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

func (s GetSessionResponseBodyDataPendingInterruptAuthorizationScope) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetActions() []*string {
	return s.Actions
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetEnvironment() *string {
	return s.Environment
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetModificationAssets() []*string {
	return s.ModificationAssets
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetRoundCount() *int64 {
	return s.RoundCount
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetScopeTemplateDigest() *string {
	return s.ScopeTemplateDigest
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) GetTargetId() *string {
	return s.TargetId
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetActions(v []*string) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.Actions = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetEnvironment(v string) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.Environment = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetModificationAssets(v []*string) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.ModificationAssets = v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetRoundCount(v int64) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.RoundCount = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetScopeTemplateDigest(v string) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.ScopeTemplateDigest = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) SetTargetId(v string) *GetSessionResponseBodyDataPendingInterruptAuthorizationScope {
	s.TargetId = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptAuthorizationScope) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataPendingInterruptBusinessTaskRef struct {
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

func (s GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) SetId(v string) *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) SetPlanRevision(v int64) *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef {
	s.PlanRevision = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) SetType(v string) *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptBusinessTaskRef) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataPendingInterruptExecutionStrategy struct {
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

func (s GetSessionResponseBodyDataPendingInterruptExecutionStrategy) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataPendingInterruptExecutionStrategy) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) GetCaseConcurrency() *int64 {
	return s.CaseConcurrency
}

func (s *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) GetTimeoutSeconds() *float64 {
	return s.TimeoutSeconds
}

func (s *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) SetCaseConcurrency(v int64) *GetSessionResponseBodyDataPendingInterruptExecutionStrategy {
	s.CaseConcurrency = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) SetTimeoutSeconds(v float64) *GetSessionResponseBodyDataPendingInterruptExecutionStrategy {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptExecutionStrategy) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataPendingInterruptTargetTaskRef struct {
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

func (s GetSessionResponseBodyDataPendingInterruptTargetTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataPendingInterruptTargetTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) SetBusinessTaskId(v string) *GetSessionResponseBodyDataPendingInterruptTargetTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) SetId(v string) *GetSessionResponseBodyDataPendingInterruptTargetTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) SetSessionId(v string) *GetSessionResponseBodyDataPendingInterruptTargetTaskRef {
	s.SessionId = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) SetType(v string) *GetSessionResponseBodyDataPendingInterruptTargetTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataPendingInterruptTargetTaskRef) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataRequestedRun struct {
	// 本轮持久化绑定的业务测试任务。无已验证的绑定时返回空数组。
	//
	// This parameter is required.
	BusinessTaskRefs []*GetSessionResponseBodyDataRequestedRunBusinessTaskRefs `json:"BusinessTaskRefs,omitempty" xml:"BusinessTaskRefs,omitempty" type:"Repeated"`
	// 同一读视图中指定轮次的水位，替换本地快照后用作续读 AfterSequence。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	LastSequence *string `json:"LastSequence,omitempty" xml:"LastSequence,omitempty"`
	// 终态时提供。
	//
	// example:
	//
	// success
	Outcome *string `json:"Outcome,omitempty" xml:"Outcome,omitempty"`
	// 此轮受理时固定的目录范围与目标信息。仅提交结构化范围时返回。
	ResolvedScopes []*GetSessionResponseBodyDataRequestedRunResolvedScopes `json:"ResolvedScopes,omitempty" xml:"ResolvedScopes,omitempty" type:"Repeated"`
	// 运行 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1cf936e7-dad9-5e91-97aa-b50a6c958174
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// accepted
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 任务引用列表。
	TaskRefs []*GetSessionResponseBodyDataRequestedRunTaskRefs `json:"TaskRefs,omitempty" xml:"TaskRefs,omitempty" type:"Repeated"`
}

func (s GetSessionResponseBodyDataRequestedRun) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRun) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRun) GetBusinessTaskRefs() []*GetSessionResponseBodyDataRequestedRunBusinessTaskRefs {
	return s.BusinessTaskRefs
}

func (s *GetSessionResponseBodyDataRequestedRun) GetLastSequence() *string {
	return s.LastSequence
}

func (s *GetSessionResponseBodyDataRequestedRun) GetOutcome() *string {
	return s.Outcome
}

func (s *GetSessionResponseBodyDataRequestedRun) GetResolvedScopes() []*GetSessionResponseBodyDataRequestedRunResolvedScopes {
	return s.ResolvedScopes
}

func (s *GetSessionResponseBodyDataRequestedRun) GetRunId() *string {
	return s.RunId
}

func (s *GetSessionResponseBodyDataRequestedRun) GetStatus() *string {
	return s.Status
}

func (s *GetSessionResponseBodyDataRequestedRun) GetTaskRefs() []*GetSessionResponseBodyDataRequestedRunTaskRefs {
	return s.TaskRefs
}

func (s *GetSessionResponseBodyDataRequestedRun) SetBusinessTaskRefs(v []*GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) *GetSessionResponseBodyDataRequestedRun {
	s.BusinessTaskRefs = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetLastSequence(v string) *GetSessionResponseBodyDataRequestedRun {
	s.LastSequence = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetOutcome(v string) *GetSessionResponseBodyDataRequestedRun {
	s.Outcome = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetResolvedScopes(v []*GetSessionResponseBodyDataRequestedRunResolvedScopes) *GetSessionResponseBodyDataRequestedRun {
	s.ResolvedScopes = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetRunId(v string) *GetSessionResponseBodyDataRequestedRun {
	s.RunId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetStatus(v string) *GetSessionResponseBodyDataRequestedRun {
	s.Status = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) SetTaskRefs(v []*GetSessionResponseBodyDataRequestedRunTaskRefs) *GetSessionResponseBodyDataRequestedRun {
	s.TaskRefs = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRun) Validate() error {
	if s.BusinessTaskRefs != nil {
		for _, item := range s.BusinessTaskRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ResolvedScopes != nil {
		for _, item := range s.ResolvedScopes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TaskRefs != nil {
		for _, item := range s.TaskRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataRequestedRunBusinessTaskRefs struct {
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

func (s GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) GetPlanRevision() *int64 {
	return s.PlanRevision
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) SetId(v string) *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) SetPlanRevision(v int64) *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs {
	s.PlanRevision = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) SetType(v string) *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunBusinessTaskRefs) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataRequestedRunResolvedScopes struct {
	// 本轮受理时的对象功能目录修订号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 12
	CatalogRevision *int64 `json:"CatalogRevision,omitempty" xml:"CatalogRevision,omitempty"`
	// This parameter is required.
	Features []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures `json:"Features,omitempty" xml:"Features,omitempty" type:"Repeated"`
	// 提交轮次时选用的范围模式，取值为 modules 或 features。
	//
	// This parameter is required.
	//
	// example:
	//
	// modules
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// 固定范围包含的模块 ID 列表。
	//
	// This parameter is required.
	ModuleIds []*string `json:"ModuleIds,omitempty" xml:"ModuleIds,omitempty" type:"Repeated"`
	// 本轮固定范围所关联的测试对象 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-48d9-94b4-6eb1f7613d12
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// 本轮固定范围所关联的对象类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// service
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopes) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopes) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetCatalogRevision() *int64 {
	return s.CatalogRevision
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetFeatures() []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	return s.Features
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetMode() *string {
	return s.Mode
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetModuleIds() []*string {
	return s.ModuleIds
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetCatalogRevision(v int64) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.CatalogRevision = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetFeatures(v []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.Features = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetMode(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.Mode = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetModuleIds(v []*string) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.ModuleIds = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetObjectId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.ObjectId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) SetObjectType(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopes {
	s.ObjectType = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopes) Validate() error {
	if s.Features != nil {
		for _, item := range s.Features {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures struct {
	// 本轮固定的功能点 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 该功能点所属的模块 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	ModuleId *string `json:"ModuleId,omitempty" xml:"ModuleId,omitempty"`
	// 本轮受理时记录的模块名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 订单查询
	ModuleName *string `json:"ModuleName,omitempty" xml:"ModuleName,omitempty"`
	// 本轮受理时记录的功能点名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 按订单号查询
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 本轮受理时固定的功能点修订号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// This parameter is required.
	TargetScope *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope `json:"TargetScope,omitempty" xml:"TargetScope,omitempty" type:"Struct"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetFeatureId() *string {
	return s.FeatureId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetModuleId() *string {
	return s.ModuleId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetModuleName() *string {
	return s.ModuleName
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetName() *string {
	return s.Name
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetRevision() *int64 {
	return s.Revision
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) GetTargetScope() *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope {
	return s.TargetScope
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetFeatureId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.FeatureId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetModuleId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.ModuleId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetModuleName(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.ModuleName = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetName(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.Name = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetRevision(v int64) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.Revision = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) SetTargetScope(v *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures {
	s.TargetScope = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeatures) Validate() error {
	if s.TargetScope != nil {
		if err := s.TargetScope.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope struct {
	Apis []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis `json:"Apis,omitempty" xml:"Apis,omitempty" type:"Repeated"`
	// 固定范围引用的接入配置 ID 列表。
	ConfigIds []*string                                                                           `json:"ConfigIds,omitempty" xml:"ConfigIds,omitempty" type:"Repeated"`
	Scenarios []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios `json:"Scenarios,omitempty" xml:"Scenarios,omitempty" type:"Repeated"`
	// 固定范围引用的目标 ID 列表。
	TargetIds []*string `json:"TargetIds,omitempty" xml:"TargetIds,omitempty" type:"Repeated"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) GetApis() []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	return s.Apis
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) GetConfigIds() []*string {
	return s.ConfigIds
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) GetScenarios() []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	return s.Scenarios
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) GetTargetIds() []*string {
	return s.TargetIds
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) SetApis(v []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope {
	s.Apis = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) SetConfigIds(v []*string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope {
	s.ConfigIds = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) SetScenarios(v []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope {
	s.Scenarios = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) SetTargetIds(v []*string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope {
	s.TargetIds = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScope) Validate() error {
	if s.Apis != nil {
		for _, item := range s.Apis {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Scenarios != nil {
		for _, item := range s.Scenarios {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis struct {
	// 该接口操作绑定的接入配置键，有值时返回。
	//
	// example:
	//
	// daily
	AccessConfigKey *string `json:"AccessConfigKey,omitempty" xml:"AccessConfigKey,omitempty"`
	// 该接口操作绑定的接入配置 ID，有值时返回。
	//
	// example:
	//
	// de608ced-5ecb-4bd9-94b4-6eb1f7613d10
	ConfigId       *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	DocumentedOnly *bool   `json:"DocumentedOnly,omitempty" xml:"DocumentedOnly,omitempty"`
	// 该接口操作的 HTTP 方法。
	//
	// This parameter is required.
	//
	// example:
	//
	// GET
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// 关联接口操作的标识，有值时返回。
	//
	// example:
	//
	// GetOrder
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// 该接口操作的相对路径，可以包含路径参数。
	//
	// This parameter is required.
	//
	// example:
	//
	// /orders/{orderId}
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// 该接口操作绑定的目标 ID，有值时返回。
	//
	// example:
	//
	// de608ced-5ecb-4b9b-94b4-6eb1f7613d09
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetAccessConfigKey() *string {
	return s.AccessConfigKey
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetConfigId() *string {
	return s.ConfigId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetDocumentedOnly() *bool {
	return s.DocumentedOnly
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetMethod() *string {
	return s.Method
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetOperationId() *string {
	return s.OperationId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetPath() *string {
	return s.Path
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) GetTargetId() *string {
	return s.TargetId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetAccessConfigKey(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.AccessConfigKey = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetConfigId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.ConfigId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetDocumentedOnly(v bool) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.DocumentedOnly = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetMethod(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.Method = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetOperationId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.OperationId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetPath(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.Path = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) SetTargetId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis {
	s.TargetId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeApis) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios struct {
	// 该业务场景的执行约束列表。
	Constraints []*string `json:"Constraints,omitempty" xml:"Constraints,omitempty" type:"Repeated"`
	// 业务场景的预期结果，有值时返回。
	//
	// example:
	//
	// 返回指定订单的详情
	Expected *string `json:"Expected,omitempty" xml:"Expected,omitempty"`
	// 本轮固定的业务场景 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// order-query-by-id
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 本轮固定的业务场景名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 查询已存在的订单
	Name       *string                                                                                       `json:"Name,omitempty" xml:"Name,omitempty"`
	Operations []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations `json:"Operations,omitempty" xml:"Operations,omitempty" type:"Repeated"`
	// 该业务场景必须验证的断言列表。
	RequiredAssertions []*string `json:"RequiredAssertions,omitempty" xml:"RequiredAssertions,omitempty" type:"Repeated"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetConstraints() []*string {
	return s.Constraints
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetExpected() *string {
	return s.Expected
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetName() *string {
	return s.Name
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetOperations() []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	return s.Operations
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) GetRequiredAssertions() []*string {
	return s.RequiredAssertions
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetConstraints(v []*string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.Constraints = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetExpected(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.Expected = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetName(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.Name = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetOperations(v []*GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.Operations = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) SetRequiredAssertions(v []*string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios {
	s.RequiredAssertions = v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenarios) Validate() error {
	if s.Operations != nil {
		for _, item := range s.Operations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations struct {
	// 该接口操作绑定的接入配置键，有值时返回。
	//
	// example:
	//
	// daily
	AccessConfigKey *string `json:"AccessConfigKey,omitempty" xml:"AccessConfigKey,omitempty"`
	// 该接口操作绑定的接入配置 ID，有值时返回。
	//
	// example:
	//
	// de608ced-5ecb-4bd9-94b4-6eb1f7613d10
	ConfigId       *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	DocumentedOnly *bool   `json:"DocumentedOnly,omitempty" xml:"DocumentedOnly,omitempty"`
	// 该接口操作的 HTTP 方法。
	//
	// This parameter is required.
	//
	// example:
	//
	// GET
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// 关联接口操作的标识，有值时返回。
	//
	// example:
	//
	// GetOrder
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// 该接口操作的相对路径，可以包含路径参数。
	//
	// This parameter is required.
	//
	// example:
	//
	// /orders/{orderId}
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// 该接口操作绑定的目标 ID，有值时返回。
	//
	// example:
	//
	// de608ced-5ecb-4b9b-94b4-6eb1f7613d09
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetAccessConfigKey() *string {
	return s.AccessConfigKey
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetConfigId() *string {
	return s.ConfigId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetDocumentedOnly() *bool {
	return s.DocumentedOnly
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetMethod() *string {
	return s.Method
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetOperationId() *string {
	return s.OperationId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetPath() *string {
	return s.Path
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) GetTargetId() *string {
	return s.TargetId
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetAccessConfigKey(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.AccessConfigKey = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetConfigId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.ConfigId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetDocumentedOnly(v bool) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.DocumentedOnly = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetMethod(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.Method = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetOperationId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.OperationId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetPath(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.Path = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) SetTargetId(v string) *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations {
	s.TargetId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunResolvedScopesFeaturesTargetScopeScenariosOperations) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataRequestedRunTaskRefs struct {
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

func (s GetSessionResponseBodyDataRequestedRunTaskRefs) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataRequestedRunTaskRefs) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) SetBusinessTaskId(v string) *GetSessionResponseBodyDataRequestedRunTaskRefs {
	s.BusinessTaskId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) SetId(v string) *GetSessionResponseBodyDataRequestedRunTaskRefs {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) SetSessionId(v string) *GetSessionResponseBodyDataRequestedRunTaskRefs {
	s.SessionId = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) SetType(v string) *GetSessionResponseBodyDataRequestedRunTaskRefs {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataRequestedRunTaskRefs) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataResourceRefs struct {
	// 附件列表。
	Attachments []*GetSessionResponseBodyDataResourceRefsAttachments `json:"Attachments,omitempty" xml:"Attachments,omitempty" type:"Repeated"`
	// 会话历次运行累计引用的知识文件和目录。
	KnowledgeRefs []*GetSessionResponseBodyDataResourceRefsKnowledgeRefs `json:"KnowledgeRefs,omitempty" xml:"KnowledgeRefs,omitempty" type:"Repeated"`
	// 测试对象引用列表。
	TestObjectRefs []*GetSessionResponseBodyDataResourceRefsTestObjectRefs `json:"TestObjectRefs,omitempty" xml:"TestObjectRefs,omitempty" type:"Repeated"`
}

func (s GetSessionResponseBodyDataResourceRefs) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataResourceRefs) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataResourceRefs) GetAttachments() []*GetSessionResponseBodyDataResourceRefsAttachments {
	return s.Attachments
}

func (s *GetSessionResponseBodyDataResourceRefs) GetKnowledgeRefs() []*GetSessionResponseBodyDataResourceRefsKnowledgeRefs {
	return s.KnowledgeRefs
}

func (s *GetSessionResponseBodyDataResourceRefs) GetTestObjectRefs() []*GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	return s.TestObjectRefs
}

func (s *GetSessionResponseBodyDataResourceRefs) SetAttachments(v []*GetSessionResponseBodyDataResourceRefsAttachments) *GetSessionResponseBodyDataResourceRefs {
	s.Attachments = v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefs) SetKnowledgeRefs(v []*GetSessionResponseBodyDataResourceRefsKnowledgeRefs) *GetSessionResponseBodyDataResourceRefs {
	s.KnowledgeRefs = v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefs) SetTestObjectRefs(v []*GetSessionResponseBodyDataResourceRefsTestObjectRefs) *GetSessionResponseBodyDataResourceRefs {
	s.TestObjectRefs = v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefs) Validate() error {
	if s.Attachments != nil {
		for _, item := range s.Attachments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.KnowledgeRefs != nil {
		for _, item := range s.KnowledgeRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TestObjectRefs != nil {
		for _, item := range s.TestObjectRefs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionResponseBodyDataResourceRefsAttachments struct {
	// 上传 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// 用量。
	//
	// This parameter is required.
	//
	// example:
	//
	// test_input
	Usage *string `json:"Usage,omitempty" xml:"Usage,omitempty"`
}

func (s GetSessionResponseBodyDataResourceRefsAttachments) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataResourceRefsAttachments) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataResourceRefsAttachments) GetUploadId() *string {
	return s.UploadId
}

func (s *GetSessionResponseBodyDataResourceRefsAttachments) GetUsage() *string {
	return s.Usage
}

func (s *GetSessionResponseBodyDataResourceRefsAttachments) SetUploadId(v string) *GetSessionResponseBodyDataResourceRefsAttachments {
	s.UploadId = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsAttachments) SetUsage(v string) *GetSessionResponseBodyDataResourceRefsAttachments {
	s.Usage = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsAttachments) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataResourceRefsKnowledgeRefs struct {
	// 相对于知识库根目录的路径。
	//
	// example:
	//
	// regression/login
	DirectoryPath *string `json:"DirectoryPath,omitempty" xml:"DirectoryPath,omitempty"`
	// 文件 ID。
	//
	// example:
	//
	// e558484f-2726-5c7c-8d7f-917dec4c80eb
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// 知识库 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
}

func (s GetSessionResponseBodyDataResourceRefsKnowledgeRefs) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataResourceRefsKnowledgeRefs) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) GetDirectoryPath() *string {
	return s.DirectoryPath
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) GetFileId() *string {
	return s.FileId
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) SetDirectoryPath(v string) *GetSessionResponseBodyDataResourceRefsKnowledgeRefs {
	s.DirectoryPath = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) SetFileId(v string) *GetSessionResponseBodyDataResourceRefsKnowledgeRefs {
	s.FileId = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) SetKnowledgeBaseId(v string) *GetSessionResponseBodyDataResourceRefsKnowledgeRefs {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsKnowledgeRefs) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataResourceRefsTestObjectRefs struct {
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 测试对象所属类型，用于区分 Web 应用、服务、智能体或技能。
	//
	// This parameter is required.
	//
	// example:
	//
	// web_app
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 测试对象引用类型。current_object 表示当前对象，agent_snapshot 表示指定版本的智能体快照。
	//
	// This parameter is required.
	//
	// example:
	//
	// current_object
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 修订版本。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s GetSessionResponseBodyDataResourceRefsTestObjectRefs) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataResourceRefsTestObjectRefs) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) GetDigest() *string {
	return s.Digest
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) GetRefType() *string {
	return s.RefType
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) GetRevision() *int64 {
	return s.Revision
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) SetDigest(v string) *GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	s.Digest = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) SetId(v string) *GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) SetObjectType(v string) *GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	s.ObjectType = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) SetRefType(v string) *GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	s.RefType = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) SetRevision(v int64) *GetSessionResponseBodyDataResourceRefsTestObjectRefs {
	s.Revision = &v
	return s
}

func (s *GetSessionResponseBodyDataResourceRefsTestObjectRefs) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataTasks struct {
	// 业务任务引用。
	BusinessTaskRef *GetSessionResponseBodyDataTasksBusinessTaskRef `json:"BusinessTaskRef,omitempty" xml:"BusinessTaskRef,omitempty" type:"Struct"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 处理阶段。
	//
	// This parameter is required.
	//
	// example:
	//
	// running
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// 任务引用。
	//
	// This parameter is required.
	TaskRef *GetSessionResponseBodyDataTasksTaskRef `json:"TaskRef,omitempty" xml:"TaskRef,omitempty" type:"Struct"`
}

func (s GetSessionResponseBodyDataTasks) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataTasks) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataTasks) GetBusinessTaskRef() *GetSessionResponseBodyDataTasksBusinessTaskRef {
	return s.BusinessTaskRef
}

func (s *GetSessionResponseBodyDataTasks) GetName() *string {
	return s.Name
}

func (s *GetSessionResponseBodyDataTasks) GetRevision() *int64 {
	return s.Revision
}

func (s *GetSessionResponseBodyDataTasks) GetStage() *string {
	return s.Stage
}

func (s *GetSessionResponseBodyDataTasks) GetTaskRef() *GetSessionResponseBodyDataTasksTaskRef {
	return s.TaskRef
}

func (s *GetSessionResponseBodyDataTasks) SetBusinessTaskRef(v *GetSessionResponseBodyDataTasksBusinessTaskRef) *GetSessionResponseBodyDataTasks {
	s.BusinessTaskRef = v
	return s
}

func (s *GetSessionResponseBodyDataTasks) SetName(v string) *GetSessionResponseBodyDataTasks {
	s.Name = &v
	return s
}

func (s *GetSessionResponseBodyDataTasks) SetRevision(v int64) *GetSessionResponseBodyDataTasks {
	s.Revision = &v
	return s
}

func (s *GetSessionResponseBodyDataTasks) SetStage(v string) *GetSessionResponseBodyDataTasks {
	s.Stage = &v
	return s
}

func (s *GetSessionResponseBodyDataTasks) SetTaskRef(v *GetSessionResponseBodyDataTasksTaskRef) *GetSessionResponseBodyDataTasks {
	s.TaskRef = v
	return s
}

func (s *GetSessionResponseBodyDataTasks) Validate() error {
	if s.BusinessTaskRef != nil {
		if err := s.BusinessTaskRef.Validate(); err != nil {
			return err
		}
	}
	if s.TaskRef != nil {
		if err := s.TaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSessionResponseBodyDataTasksBusinessTaskRef struct {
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

func (s GetSessionResponseBodyDataTasksBusinessTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataTasksBusinessTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) SetBusinessTaskId(v string) *GetSessionResponseBodyDataTasksBusinessTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) SetId(v string) *GetSessionResponseBodyDataTasksBusinessTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) SetSessionId(v string) *GetSessionResponseBodyDataTasksBusinessTaskRef {
	s.SessionId = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) SetType(v string) *GetSessionResponseBodyDataTasksBusinessTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksBusinessTaskRef) Validate() error {
	return dara.Validate(s)
}

type GetSessionResponseBodyDataTasksTaskRef struct {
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

func (s GetSessionResponseBodyDataTasksTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetSessionResponseBodyDataTasksTaskRef) GoString() string {
	return s.String()
}

func (s *GetSessionResponseBodyDataTasksTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetSessionResponseBodyDataTasksTaskRef) GetId() *string {
	return s.Id
}

func (s *GetSessionResponseBodyDataTasksTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *GetSessionResponseBodyDataTasksTaskRef) GetType() *string {
	return s.Type
}

func (s *GetSessionResponseBodyDataTasksTaskRef) SetBusinessTaskId(v string) *GetSessionResponseBodyDataTasksTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksTaskRef) SetId(v string) *GetSessionResponseBodyDataTasksTaskRef {
	s.Id = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksTaskRef) SetSessionId(v string) *GetSessionResponseBodyDataTasksTaskRef {
	s.SessionId = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksTaskRef) SetType(v string) *GetSessionResponseBodyDataTasksTaskRef {
	s.Type = &v
	return s
}

func (s *GetSessionResponseBodyDataTasksTaskRef) Validate() error {
	return dara.Validate(s)
}
