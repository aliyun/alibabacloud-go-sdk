// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartSessionRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v *StartSessionRunRequestMessage) *StartSessionRunRequest
	GetMessage() *StartSessionRunRequestMessage
	SetResources(v *StartSessionRunRequestResources) *StartSessionRunRequest
	GetResources() *StartSessionRunRequestResources
	SetResume(v *StartSessionRunRequestResume) *StartSessionRunRequest
	GetResume() *StartSessionRunRequestResume
	SetRunId(v string) *StartSessionRunRequest
	GetRunId() *string
	SetSessionId(v string) *StartSessionRunRequest
	GetSessionId() *string
	SetWorkspaceId(v string) *StartSessionRunRequest
	GetWorkspaceId() *string
}

type StartSessionRunRequest struct {
	// 与 Resume 恰选一项，携带用户本轮的新问题。
	Message *StartSessionRunRequestMessage `json:"Message,omitempty" xml:"Message,omitempty" type:"Struct"`
	// 本轮使用的工作空间资源引用，可省略。已解析的文档或图片使用 KnowledgeRefs。
	Resources *StartSessionRunRequestResources `json:"Resources,omitempty" xml:"Resources,omitempty" type:"Struct"`
	// 与 Message 恰选一项，依据 GetSession 或 STATE_SNAPSHOT 的 PendingInterrupt 回复，使用新的 RunId。
	Resume *StartSessionRunRequestResume `json:"Resume,omitempty" xml:"Resume,omitempty" type:"Struct"`
	// 调用方为一轮生成并保存的 UUID。按该轮查询、取消或重试时复用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 51c15571-98e4-432f-879a-b9a6dd7af590
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// CreateSession 返回的 Data.SessionId。
	//
	// This parameter is required.
	//
	// example:
	//
	// 65b027f1-b896-4ca8-aabb-0c97be3592df
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// 从授权工作空间配置或 ListWorkspaces 取得的 UUID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10508330-906a-4b02-94e8-665fe94085a1
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s StartSessionRunRequest) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequest) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequest) GetMessage() *StartSessionRunRequestMessage {
	return s.Message
}

func (s *StartSessionRunRequest) GetResources() *StartSessionRunRequestResources {
	return s.Resources
}

func (s *StartSessionRunRequest) GetResume() *StartSessionRunRequestResume {
	return s.Resume
}

func (s *StartSessionRunRequest) GetRunId() *string {
	return s.RunId
}

func (s *StartSessionRunRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *StartSessionRunRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *StartSessionRunRequest) SetMessage(v *StartSessionRunRequestMessage) *StartSessionRunRequest {
	s.Message = v
	return s
}

func (s *StartSessionRunRequest) SetResources(v *StartSessionRunRequestResources) *StartSessionRunRequest {
	s.Resources = v
	return s
}

func (s *StartSessionRunRequest) SetResume(v *StartSessionRunRequestResume) *StartSessionRunRequest {
	s.Resume = v
	return s
}

func (s *StartSessionRunRequest) SetRunId(v string) *StartSessionRunRequest {
	s.RunId = &v
	return s
}

func (s *StartSessionRunRequest) SetSessionId(v string) *StartSessionRunRequest {
	s.SessionId = &v
	return s
}

func (s *StartSessionRunRequest) SetWorkspaceId(v string) *StartSessionRunRequest {
	s.WorkspaceId = &v
	return s
}

func (s *StartSessionRunRequest) Validate() error {
	if s.Message != nil {
		if err := s.Message.Validate(); err != nil {
			return err
		}
	}
	if s.Resources != nil {
		if err := s.Resources.Validate(); err != nil {
			return err
		}
	}
	if s.Resume != nil {
		if err := s.Resume.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunRequestMessage struct {
	// 可选用户消息 UUID。省略时根据 SessionId 和 RunId 稳定派生。原样重试时保留原选择。
	//
	// example:
	//
	// 7a048d11-7db9-51e0-ae5d-2014369051d6
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// 用户的非空白问题，长度为 1–200000 个 UTF-16 码元。超长时返回 InvalidText。
	//
	// This parameter is required.
	//
	// example:
	//
	// 验证登录是否成功
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s StartSessionRunRequestMessage) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestMessage) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestMessage) GetMessageId() *string {
	return s.MessageId
}

func (s *StartSessionRunRequestMessage) GetText() *string {
	return s.Text
}

func (s *StartSessionRunRequestMessage) SetMessageId(v string) *StartSessionRunRequestMessage {
	s.MessageId = &v
	return s
}

func (s *StartSessionRunRequestMessage) SetText(v string) *StartSessionRunRequestMessage {
	s.Text = &v
	return s
}

func (s *StartSessionRunRequestMessage) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunRequestResources struct {
	// 引用已完成上传的文件。临时测试输入使用 CHAT_ATTACHMENT 返回的 UploadId 和 Usage=test_input。
	Attachments []*StartSessionRunRequestResourcesAttachments `json:"Attachments,omitempty" xml:"Attachments,omitempty" type:"Repeated"`
	// 最多 10 项。每项传 KnowledgeBaseId，另从 FileId 或 DirectoryPath 中恰选一项。
	KnowledgeRefs []*StartSessionRunRequestResourcesKnowledgeRefs `json:"KnowledgeRefs,omitempty" xml:"KnowledgeRefs,omitempty" type:"Repeated"`
	// 从测试对象查询取得。current_object 仅引用当前对象。agent_snapshot 使用 ObjectType=agent，并携带对应 Revision 和 Digest。
	TestObjectRefs []*StartSessionRunRequestResourcesTestObjectRefs `json:"TestObjectRefs,omitempty" xml:"TestObjectRefs,omitempty" type:"Repeated"`
}

func (s StartSessionRunRequestResources) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResources) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResources) GetAttachments() []*StartSessionRunRequestResourcesAttachments {
	return s.Attachments
}

func (s *StartSessionRunRequestResources) GetKnowledgeRefs() []*StartSessionRunRequestResourcesKnowledgeRefs {
	return s.KnowledgeRefs
}

func (s *StartSessionRunRequestResources) GetTestObjectRefs() []*StartSessionRunRequestResourcesTestObjectRefs {
	return s.TestObjectRefs
}

func (s *StartSessionRunRequestResources) SetAttachments(v []*StartSessionRunRequestResourcesAttachments) *StartSessionRunRequestResources {
	s.Attachments = v
	return s
}

func (s *StartSessionRunRequestResources) SetKnowledgeRefs(v []*StartSessionRunRequestResourcesKnowledgeRefs) *StartSessionRunRequestResources {
	s.KnowledgeRefs = v
	return s
}

func (s *StartSessionRunRequestResources) SetTestObjectRefs(v []*StartSessionRunRequestResourcesTestObjectRefs) *StartSessionRunRequestResources {
	s.TestObjectRefs = v
	return s
}

func (s *StartSessionRunRequestResources) Validate() error {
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

type StartSessionRunRequestResourcesAttachments struct {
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

func (s StartSessionRunRequestResourcesAttachments) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResourcesAttachments) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResourcesAttachments) GetUploadId() *string {
	return s.UploadId
}

func (s *StartSessionRunRequestResourcesAttachments) GetUsage() *string {
	return s.Usage
}

func (s *StartSessionRunRequestResourcesAttachments) SetUploadId(v string) *StartSessionRunRequestResourcesAttachments {
	s.UploadId = &v
	return s
}

func (s *StartSessionRunRequestResourcesAttachments) SetUsage(v string) *StartSessionRunRequestResourcesAttachments {
	s.Usage = &v
	return s
}

func (s *StartSessionRunRequestResourcesAttachments) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunRequestResourcesKnowledgeRefs struct {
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

func (s StartSessionRunRequestResourcesKnowledgeRefs) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResourcesKnowledgeRefs) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) GetDirectoryPath() *string {
	return s.DirectoryPath
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) GetFileId() *string {
	return s.FileId
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) SetDirectoryPath(v string) *StartSessionRunRequestResourcesKnowledgeRefs {
	s.DirectoryPath = &v
	return s
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) SetFileId(v string) *StartSessionRunRequestResourcesKnowledgeRefs {
	s.FileId = &v
	return s
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) SetKnowledgeBaseId(v string) *StartSessionRunRequestResourcesKnowledgeRefs {
	s.KnowledgeBaseId = &v
	return s
}

func (s *StartSessionRunRequestResourcesKnowledgeRefs) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunRequestResourcesTestObjectRefs struct {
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
	// 为当前对象的新消息选择模块（含子模块）或功能，可提交预期功能修订。服务在受理时固定范围，执行仍需授权。
	Selection *StartSessionRunRequestResourcesTestObjectRefsSelection `json:"Selection,omitempty" xml:"Selection,omitempty" type:"Struct"`
}

func (s StartSessionRunRequestResourcesTestObjectRefs) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResourcesTestObjectRefs) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetDigest() *string {
	return s.Digest
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetId() *string {
	return s.Id
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetObjectType() *string {
	return s.ObjectType
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetRefType() *string {
	return s.RefType
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetRevision() *int64 {
	return s.Revision
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) GetSelection() *StartSessionRunRequestResourcesTestObjectRefsSelection {
	return s.Selection
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetDigest(v string) *StartSessionRunRequestResourcesTestObjectRefs {
	s.Digest = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetId(v string) *StartSessionRunRequestResourcesTestObjectRefs {
	s.Id = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetObjectType(v string) *StartSessionRunRequestResourcesTestObjectRefs {
	s.ObjectType = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetRefType(v string) *StartSessionRunRequestResourcesTestObjectRefs {
	s.RefType = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetRevision(v int64) *StartSessionRunRequestResourcesTestObjectRefs {
	s.Revision = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) SetSelection(v *StartSessionRunRequestResourcesTestObjectRefsSelection) *StartSessionRunRequestResourcesTestObjectRefs {
	s.Selection = v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefs) Validate() error {
	if s.Selection != nil {
		if err := s.Selection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunRequestResourcesTestObjectRefsSelection struct {
	// Mode 为 features 时使用。传入所选功能点的 ID 列表。
	FeatureIds       []*string                                                                 `json:"FeatureIds,omitempty" xml:"FeatureIds,omitempty" type:"Repeated"`
	FeatureRevisions []*StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions `json:"FeatureRevisions,omitempty" xml:"FeatureRevisions,omitempty" type:"Repeated"`
	// 提交 Selection 时必填。modules 按模块选择，features 按功能点选择。
	//
	// example:
	//
	// modules
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// Mode 为 modules 时使用。传入所选模块的 ID 列表。
	ModuleIds []*string `json:"ModuleIds,omitempty" xml:"ModuleIds,omitempty" type:"Repeated"`
}

func (s StartSessionRunRequestResourcesTestObjectRefsSelection) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResourcesTestObjectRefsSelection) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) GetFeatureIds() []*string {
	return s.FeatureIds
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) GetFeatureRevisions() []*StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions {
	return s.FeatureRevisions
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) GetMode() *string {
	return s.Mode
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) GetModuleIds() []*string {
	return s.ModuleIds
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) SetFeatureIds(v []*string) *StartSessionRunRequestResourcesTestObjectRefsSelection {
	s.FeatureIds = v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) SetFeatureRevisions(v []*StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) *StartSessionRunRequestResourcesTestObjectRefsSelection {
	s.FeatureRevisions = v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) SetMode(v string) *StartSessionRunRequestResourcesTestObjectRefsSelection {
	s.Mode = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) SetModuleIds(v []*string) *StartSessionRunRequestResourcesTestObjectRefsSelection {
	s.ModuleIds = v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelection) Validate() error {
	if s.FeatureRevisions != nil {
		for _, item := range s.FeatureRevisions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions struct {
	// 每个 FeatureRevisions 条目必填。填写要校验修订号的功能点 ID。
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 每个 FeatureRevisions 条目必填。填写预期的功能点修订号。
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) GetFeatureId() *string {
	return s.FeatureId
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) GetRevision() *int64 {
	return s.Revision
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) SetFeatureId(v string) *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions {
	s.FeatureId = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) SetRevision(v int64) *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions {
	s.Revision = &v
	return s
}

func (s *StartSessionRunRequestResourcesTestObjectRefsSelectionFeatureRevisions) Validate() error {
	return dara.Validate(s)
}

type StartSessionRunRequestResume struct {
	// 复制当前 PendingInterrupt.InterruptId。
	//
	// This parameter is required.
	//
	// example:
	//
	// 13d81395-d3b1-5966-828e-a579284fe723
	InterruptId *string `json:"InterruptId,omitempty" xml:"InterruptId,omitempty"`
	// 用户按当前 AnswerSchema 提供的答案。保留任意 JSON 键和值。
	Payload map[string]interface{} `json:"Payload,omitempty" xml:"Payload,omitempty"`
	// resolved 时须传符合 AnswerSchema 的 Payload。cancelled 时省略 Payload。
	//
	// This parameter is required.
	//
	// example:
	//
	// resolved
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 原样复制 PendingInterrupt.TargetTaskRef，包括其 SessionId（若有）。
	//
	// This parameter is required.
	TargetTaskRef *StartSessionRunRequestResumeTargetTaskRef `json:"TargetTaskRef,omitempty" xml:"TargetTaskRef,omitempty" type:"Struct"`
}

func (s StartSessionRunRequestResume) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResume) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResume) GetInterruptId() *string {
	return s.InterruptId
}

func (s *StartSessionRunRequestResume) GetPayload() map[string]interface{} {
	return s.Payload
}

func (s *StartSessionRunRequestResume) GetStatus() *string {
	return s.Status
}

func (s *StartSessionRunRequestResume) GetTargetTaskRef() *StartSessionRunRequestResumeTargetTaskRef {
	return s.TargetTaskRef
}

func (s *StartSessionRunRequestResume) SetInterruptId(v string) *StartSessionRunRequestResume {
	s.InterruptId = &v
	return s
}

func (s *StartSessionRunRequestResume) SetPayload(v map[string]interface{}) *StartSessionRunRequestResume {
	s.Payload = v
	return s
}

func (s *StartSessionRunRequestResume) SetStatus(v string) *StartSessionRunRequestResume {
	s.Status = &v
	return s
}

func (s *StartSessionRunRequestResume) SetTargetTaskRef(v *StartSessionRunRequestResumeTargetTaskRef) *StartSessionRunRequestResume {
	s.TargetTaskRef = v
	return s
}

func (s *StartSessionRunRequestResume) Validate() error {
	if s.TargetTaskRef != nil {
		if err := s.TargetTaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type StartSessionRunRequestResumeTargetTaskRef struct {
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

func (s StartSessionRunRequestResumeTargetTaskRef) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunRequestResumeTargetTaskRef) GoString() string {
	return s.String()
}

func (s *StartSessionRunRequestResumeTargetTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *StartSessionRunRequestResumeTargetTaskRef) GetId() *string {
	return s.Id
}

func (s *StartSessionRunRequestResumeTargetTaskRef) GetSessionId() *string {
	return s.SessionId
}

func (s *StartSessionRunRequestResumeTargetTaskRef) GetType() *string {
	return s.Type
}

func (s *StartSessionRunRequestResumeTargetTaskRef) SetBusinessTaskId(v string) *StartSessionRunRequestResumeTargetTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *StartSessionRunRequestResumeTargetTaskRef) SetId(v string) *StartSessionRunRequestResumeTargetTaskRef {
	s.Id = &v
	return s
}

func (s *StartSessionRunRequestResumeTargetTaskRef) SetSessionId(v string) *StartSessionRunRequestResumeTargetTaskRef {
	s.SessionId = &v
	return s
}

func (s *StartSessionRunRequestResumeTargetTaskRef) SetType(v string) *StartSessionRunRequestResumeTargetTaskRef {
	s.Type = &v
	return s
}

func (s *StartSessionRunRequestResumeTargetTaskRef) Validate() error {
	return dara.Validate(s)
}
