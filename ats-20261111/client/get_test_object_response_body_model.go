// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetTestObjectResponseBodyData) *GetTestObjectResponseBody
	GetData() *GetTestObjectResponseBodyData
	SetRequestId(v string) *GetTestObjectResponseBody
	GetRequestId() *string
}

type GetTestObjectResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetTestObjectResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetTestObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBody) GetData() *GetTestObjectResponseBodyData {
	return s.Data
}

func (s *GetTestObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTestObjectResponseBody) SetData(v *GetTestObjectResponseBodyData) *GetTestObjectResponseBody {
	s.Data = v
	return s
}

func (s *GetTestObjectResponseBody) SetRequestId(v string) *GetTestObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTestObjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestObjectResponseBodyData struct {
	// 测试对象在不同环境下的接入配置。
	AccessConfigs []*GetTestObjectResponseBodyDataAccessConfigs `json:"AccessConfigs,omitempty" xml:"AccessConfigs,omitempty" type:"Repeated"`
	// 当前对象或工作空间支持的操作能力。
	//
	// This parameter is required.
	Capabilities *GetTestObjectResponseBodyDataCapabilities `json:"Capabilities,omitempty" xml:"Capabilities,omitempty" type:"Struct"`
	// 所选目标有有效功能点时返回覆盖计数。
	Coverage *GetTestObjectResponseBodyDataCoverage `json:"Coverage,omitempty" xml:"Coverage,omitempty" type:"Struct"`
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 执行测试时使用的目标对象引用。
	ExecutionTargetRef *GetTestObjectResponseBodyDataExecutionTargetRef `json:"ExecutionTargetRef,omitempty" xml:"ExecutionTargetRef,omitempty" type:"Struct"`
	// 对象功能目录的修订号。
	//
	// example:
	//
	// 1
	FeatureCatalogRevision *int64 `json:"FeatureCatalogRevision,omitempty" xml:"FeatureCatalogRevision,omitempty"`
	// 关联知识库中的文件或目录引用。
	KnowledgeRefs []*GetTestObjectResponseBodyDataKnowledgeRefs `json:"KnowledgeRefs,omitempty" xml:"KnowledgeRefs,omitempty" type:"Repeated"`
	// 所选目标最近一份调用者可见的终态报告。
	LatestTest *GetTestObjectResponseBodyDataLatestTest `json:"LatestTest,omitempty" xml:"LatestTest,omitempty" type:"Struct"`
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
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 测试对象引用。可从 ListTestObjects 获取。查询当前对象时使用类型和 ID，引用智能体快照时同时提供版本和摘要。
	//
	// This parameter is required.
	TestObjectRef *GetTestObjectResponseBodyDataTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
}

func (s GetTestObjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyData) GetAccessConfigs() []*GetTestObjectResponseBodyDataAccessConfigs {
	return s.AccessConfigs
}

func (s *GetTestObjectResponseBodyData) GetCapabilities() *GetTestObjectResponseBodyDataCapabilities {
	return s.Capabilities
}

func (s *GetTestObjectResponseBodyData) GetCoverage() *GetTestObjectResponseBodyDataCoverage {
	return s.Coverage
}

func (s *GetTestObjectResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetTestObjectResponseBodyData) GetDigest() *string {
	return s.Digest
}

func (s *GetTestObjectResponseBodyData) GetExecutionTargetRef() *GetTestObjectResponseBodyDataExecutionTargetRef {
	return s.ExecutionTargetRef
}

func (s *GetTestObjectResponseBodyData) GetFeatureCatalogRevision() *int64 {
	return s.FeatureCatalogRevision
}

func (s *GetTestObjectResponseBodyData) GetKnowledgeRefs() []*GetTestObjectResponseBodyDataKnowledgeRefs {
	return s.KnowledgeRefs
}

func (s *GetTestObjectResponseBodyData) GetLatestTest() *GetTestObjectResponseBodyDataLatestTest {
	return s.LatestTest
}

func (s *GetTestObjectResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetTestObjectResponseBodyData) GetRevision() *string {
	return s.Revision
}

func (s *GetTestObjectResponseBodyData) GetTestObjectRef() *GetTestObjectResponseBodyDataTestObjectRef {
	return s.TestObjectRef
}

func (s *GetTestObjectResponseBodyData) SetAccessConfigs(v []*GetTestObjectResponseBodyDataAccessConfigs) *GetTestObjectResponseBodyData {
	s.AccessConfigs = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetCapabilities(v *GetTestObjectResponseBodyDataCapabilities) *GetTestObjectResponseBodyData {
	s.Capabilities = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetCoverage(v *GetTestObjectResponseBodyDataCoverage) *GetTestObjectResponseBodyData {
	s.Coverage = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetDescription(v string) *GetTestObjectResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetTestObjectResponseBodyData) SetDigest(v string) *GetTestObjectResponseBodyData {
	s.Digest = &v
	return s
}

func (s *GetTestObjectResponseBodyData) SetExecutionTargetRef(v *GetTestObjectResponseBodyDataExecutionTargetRef) *GetTestObjectResponseBodyData {
	s.ExecutionTargetRef = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetFeatureCatalogRevision(v int64) *GetTestObjectResponseBodyData {
	s.FeatureCatalogRevision = &v
	return s
}

func (s *GetTestObjectResponseBodyData) SetKnowledgeRefs(v []*GetTestObjectResponseBodyDataKnowledgeRefs) *GetTestObjectResponseBodyData {
	s.KnowledgeRefs = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetLatestTest(v *GetTestObjectResponseBodyDataLatestTest) *GetTestObjectResponseBodyData {
	s.LatestTest = v
	return s
}

func (s *GetTestObjectResponseBodyData) SetName(v string) *GetTestObjectResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetTestObjectResponseBodyData) SetRevision(v string) *GetTestObjectResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetTestObjectResponseBodyData) SetTestObjectRef(v *GetTestObjectResponseBodyDataTestObjectRef) *GetTestObjectResponseBodyData {
	s.TestObjectRef = v
	return s
}

func (s *GetTestObjectResponseBodyData) Validate() error {
	if s.AccessConfigs != nil {
		for _, item := range s.AccessConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Capabilities != nil {
		if err := s.Capabilities.Validate(); err != nil {
			return err
		}
	}
	if s.Coverage != nil {
		if err := s.Coverage.Validate(); err != nil {
			return err
		}
	}
	if s.ExecutionTargetRef != nil {
		if err := s.ExecutionTargetRef.Validate(); err != nil {
			return err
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
	if s.LatestTest != nil {
		if err := s.LatestTest.Validate(); err != nil {
			return err
		}
	}
	if s.TestObjectRef != nil {
		if err := s.TestObjectRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestObjectResponseBodyDataAccessConfigs struct {
	// 认证类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// none
	AuthType *string `json:"AuthType,omitempty" xml:"AuthType,omitempty"`
	// 接入配置 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// 环境。
	//
	// This parameter is required.
	//
	// example:
	//
	// staging
	Environment *string `json:"Environment,omitempty" xml:"Environment,omitempty"`
	// 是否配置了凭证引用。此字段仅返回布尔值。
	//
	// This parameter is required.
	HasCredentialRefs *bool `json:"HasCredentialRefs,omitempty" xml:"HasCredentialRefs,omitempty"`
	// 键。
	//
	// This parameter is required.
	//
	// example:
	//
	// staging
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// 方式。
	//
	// This parameter is required.
	//
	// example:
	//
	// http
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 该接入配置的修订号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 接入配置所关联的目标 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// 接入目标的显示名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 订单查询服务
	TargetName *string `json:"TargetName,omitempty" xml:"TargetName,omitempty"`
	// 接入目标的类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// service
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s GetTestObjectResponseBodyDataAccessConfigs) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataAccessConfigs) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetAuthType() *string {
	return s.AuthType
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetConfigId() *string {
	return s.ConfigId
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetEnvironment() *string {
	return s.Environment
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetHasCredentialRefs() *bool {
	return s.HasCredentialRefs
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetKey() *string {
	return s.Key
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetMethod() *string {
	return s.Method
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetName() *string {
	return s.Name
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetTargetId() *string {
	return s.TargetId
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetTargetName() *string {
	return s.TargetName
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) GetTargetType() *string {
	return s.TargetType
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetAuthType(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.AuthType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetConfigId(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.ConfigId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetEnvironment(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.Environment = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetHasCredentialRefs(v bool) *GetTestObjectResponseBodyDataAccessConfigs {
	s.HasCredentialRefs = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetKey(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.Key = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetMethod(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.Method = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetName(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.Name = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetRevision(v int64) *GetTestObjectResponseBodyDataAccessConfigs {
	s.Revision = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetTargetId(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.TargetId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetTargetName(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.TargetName = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) SetTargetType(v string) *GetTestObjectResponseBodyDataAccessConfigs {
	s.TargetType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataAccessConfigs) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataCapabilities struct {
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

func (s GetTestObjectResponseBodyDataCapabilities) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataCapabilities) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataCapabilities) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetTestObjectResponseBodyDataCapabilities) GetSupportsCaseGeneration() *bool {
	return s.SupportsCaseGeneration
}

func (s *GetTestObjectResponseBodyDataCapabilities) GetSupportsConversationTesting() *bool {
	return s.SupportsConversationTesting
}

func (s *GetTestObjectResponseBodyDataCapabilities) GetSupportsStructuredTesting() *bool {
	return s.SupportsStructuredTesting
}

func (s *GetTestObjectResponseBodyDataCapabilities) SetObjectType(v string) *GetTestObjectResponseBodyDataCapabilities {
	s.ObjectType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCapabilities) SetSupportsCaseGeneration(v bool) *GetTestObjectResponseBodyDataCapabilities {
	s.SupportsCaseGeneration = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCapabilities) SetSupportsConversationTesting(v bool) *GetTestObjectResponseBodyDataCapabilities {
	s.SupportsConversationTesting = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCapabilities) SetSupportsStructuredTesting(v bool) *GetTestObjectResponseBodyDataCapabilities {
	s.SupportsStructuredTesting = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCapabilities) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataCoverage struct {
	// 有可见的当前版本用例覆盖的有效功能点数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 8
	Covered *int64 `json:"Covered,omitempty" xml:"Covered,omitempty"`
	// 所选目标的有效功能点总数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 12
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s GetTestObjectResponseBodyDataCoverage) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataCoverage) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataCoverage) GetCovered() *int64 {
	return s.Covered
}

func (s *GetTestObjectResponseBodyDataCoverage) GetTotal() *int64 {
	return s.Total
}

func (s *GetTestObjectResponseBodyDataCoverage) SetCovered(v int64) *GetTestObjectResponseBodyDataCoverage {
	s.Covered = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCoverage) SetTotal(v int64) *GetTestObjectResponseBodyDataCoverage {
	s.Total = &v
	return s
}

func (s *GetTestObjectResponseBodyDataCoverage) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataExecutionTargetRef struct {
	// 固定智能体快照的 SHA-256 摘要，须与 Revision 匹配。引用当前对象时省略。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 目标对象的 ID，可从 ListTestObjects 返回的同一引用中取得。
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
	// agent
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 测试对象引用类型。current_object 表示当前对象，agent_snapshot 表示指定版本的智能体快照。
	//
	// This parameter is required.
	//
	// example:
	//
	// agent_snapshot
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 固定智能体快照的版本号。引用当前对象时省略。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s GetTestObjectResponseBodyDataExecutionTargetRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataExecutionTargetRef) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) GetDigest() *string {
	return s.Digest
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) GetId() *string {
	return s.Id
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) GetRefType() *string {
	return s.RefType
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) SetDigest(v string) *GetTestObjectResponseBodyDataExecutionTargetRef {
	s.Digest = &v
	return s
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) SetId(v string) *GetTestObjectResponseBodyDataExecutionTargetRef {
	s.Id = &v
	return s
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) SetObjectType(v string) *GetTestObjectResponseBodyDataExecutionTargetRef {
	s.ObjectType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) SetRefType(v string) *GetTestObjectResponseBodyDataExecutionTargetRef {
	s.RefType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) SetRevision(v int64) *GetTestObjectResponseBodyDataExecutionTargetRef {
	s.Revision = &v
	return s
}

func (s *GetTestObjectResponseBodyDataExecutionTargetRef) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataKnowledgeRefs struct {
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

func (s GetTestObjectResponseBodyDataKnowledgeRefs) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataKnowledgeRefs) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) GetDirectoryPath() *string {
	return s.DirectoryPath
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) GetFileId() *string {
	return s.FileId
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) SetDirectoryPath(v string) *GetTestObjectResponseBodyDataKnowledgeRefs {
	s.DirectoryPath = &v
	return s
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) SetFileId(v string) *GetTestObjectResponseBodyDataKnowledgeRefs {
	s.FileId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) SetKnowledgeBaseId(v string) *GetTestObjectResponseBodyDataKnowledgeRefs {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataKnowledgeRefs) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataLatestTest struct {
	// 报告中的用例总数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 12
	CaseCount *int64 `json:"CaseCount,omitempty" xml:"CaseCount,omitempty"`
	// 报告所属的会话标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// 执行异常的用例数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExecutionFailed *int64 `json:"ExecutionFailed,omitempty" xml:"ExecutionFailed,omitempty"`
	// 生成该报告的执行标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 83a60031-6fc3-4e6e-90f1-742ef5231e16
	ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
	// 断言失败的用例数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Failed *int64 `json:"Failed,omitempty" xml:"Failed,omitempty"`
	// 报告记录的 UTC 结束时间，有值时返回。
	//
	// example:
	//
	// 2026-11-11T06:30:00Z
	FinishedAt *string `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// 未评估的用例数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	NotEvaluated *int64 `json:"NotEvaluated,omitempty" xml:"NotEvaluated,omitempty"`
	// 通过的用例数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 8
	Passed *int64 `json:"Passed,omitempty" xml:"Passed,omitempty"`
	// 报告修订号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 报告所属的会话任务标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// 5c8715e2-bc3d-46c8-bd08-c5028f32c77e
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// 报告标题。
	//
	// This parameter is required.
	//
	// example:
	//
	// 订单查询接口回归
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s GetTestObjectResponseBodyDataLatestTest) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataLatestTest) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetCaseCount() *int64 {
	return s.CaseCount
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetExecutionFailed() *int64 {
	return s.ExecutionFailed
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetFailed() *int64 {
	return s.Failed
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetNotEvaluated() *int64 {
	return s.NotEvaluated
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetPassed() *int64 {
	return s.Passed
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetTestObjectResponseBodyDataLatestTest) GetTitle() *string {
	return s.Title
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetCaseCount(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.CaseCount = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetConversationId(v string) *GetTestObjectResponseBodyDataLatestTest {
	s.ConversationId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetExecutionFailed(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.ExecutionFailed = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetExecutionId(v string) *GetTestObjectResponseBodyDataLatestTest {
	s.ExecutionId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetFailed(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.Failed = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetFinishedAt(v string) *GetTestObjectResponseBodyDataLatestTest {
	s.FinishedAt = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetNotEvaluated(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.NotEvaluated = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetPassed(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.Passed = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetRevision(v int64) *GetTestObjectResponseBodyDataLatestTest {
	s.Revision = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetTaskId(v string) *GetTestObjectResponseBodyDataLatestTest {
	s.TaskId = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) SetTitle(v string) *GetTestObjectResponseBodyDataLatestTest {
	s.Title = &v
	return s
}

func (s *GetTestObjectResponseBodyDataLatestTest) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectResponseBodyDataTestObjectRef struct {
	// 固定智能体快照的 SHA-256 摘要，须与 Revision 匹配。引用当前对象时省略。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 目标对象的 ID，可从 ListTestObjects 返回的同一引用中取得。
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
	// agent
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 测试对象引用类型。current_object 表示当前对象，agent_snapshot 表示指定版本的智能体快照。
	//
	// This parameter is required.
	//
	// example:
	//
	// agent_snapshot
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 固定智能体快照的版本号。引用当前对象时省略。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s GetTestObjectResponseBodyDataTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponseBodyDataTestObjectRef) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) GetId() *string {
	return s.Id
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) SetDigest(v string) *GetTestObjectResponseBodyDataTestObjectRef {
	s.Digest = &v
	return s
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) SetId(v string) *GetTestObjectResponseBodyDataTestObjectRef {
	s.Id = &v
	return s
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) SetObjectType(v string) *GetTestObjectResponseBodyDataTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) SetRefType(v string) *GetTestObjectResponseBodyDataTestObjectRef {
	s.RefType = &v
	return s
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) SetRevision(v int64) *GetTestObjectResponseBodyDataTestObjectRef {
	s.Revision = &v
	return s
}

func (s *GetTestObjectResponseBodyDataTestObjectRef) Validate() error {
	return dara.Validate(s)
}
