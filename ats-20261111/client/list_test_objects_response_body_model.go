// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTestObjectsResponseBodyData) *ListTestObjectsResponseBody
	GetData() *ListTestObjectsResponseBodyData
	SetRequestId(v string) *ListTestObjectsResponseBody
	GetRequestId() *string
}

type ListTestObjectsResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListTestObjectsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListTestObjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponseBody) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponseBody) GetData() *ListTestObjectsResponseBodyData {
	return s.Data
}

func (s *ListTestObjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTestObjectsResponseBody) SetData(v *ListTestObjectsResponseBodyData) *ListTestObjectsResponseBody {
	s.Data = v
	return s
}

func (s *ListTestObjectsResponseBody) SetRequestId(v string) *ListTestObjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTestObjectsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectsResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListTestObjectsResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 单页最多返回的记录数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 分页令牌。继续查询时沿用上一页返回的值，并保持筛选条件一致。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListTestObjectsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListTestObjectsResponseBodyData) GetItems() []*ListTestObjectsResponseBodyDataItems {
	return s.Items
}

func (s *ListTestObjectsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectsResponseBodyData) SetHasMore(v bool) *ListTestObjectsResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListTestObjectsResponseBodyData) SetItems(v []*ListTestObjectsResponseBodyDataItems) *ListTestObjectsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListTestObjectsResponseBodyData) SetMaxResults(v int32) *ListTestObjectsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectsResponseBodyData) SetNextToken(v string) *ListTestObjectsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTestObjectsResponseBodyDataItems struct {
	// 当前对象或工作空间支持的操作能力。
	//
	// This parameter is required.
	Capabilities *ListTestObjectsResponseBodyDataItemsCapabilities `json:"Capabilities,omitempty" xml:"Capabilities,omitempty" type:"Struct"`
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
	TestObjectRef *ListTestObjectsResponseBodyDataItemsTestObjectRef `json:"TestObjectRef,omitempty" xml:"TestObjectRef,omitempty" type:"Struct"`
}

func (s ListTestObjectsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponseBodyDataItems) GetCapabilities() *ListTestObjectsResponseBodyDataItemsCapabilities {
	return s.Capabilities
}

func (s *ListTestObjectsResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListTestObjectsResponseBodyDataItems) GetDigest() *string {
	return s.Digest
}

func (s *ListTestObjectsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListTestObjectsResponseBodyDataItems) GetRevision() *string {
	return s.Revision
}

func (s *ListTestObjectsResponseBodyDataItems) GetTestObjectRef() *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	return s.TestObjectRef
}

func (s *ListTestObjectsResponseBodyDataItems) SetCapabilities(v *ListTestObjectsResponseBodyDataItemsCapabilities) *ListTestObjectsResponseBodyDataItems {
	s.Capabilities = v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) SetDescription(v string) *ListTestObjectsResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) SetDigest(v string) *ListTestObjectsResponseBodyDataItems {
	s.Digest = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) SetName(v string) *ListTestObjectsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) SetRevision(v string) *ListTestObjectsResponseBodyDataItems {
	s.Revision = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) SetTestObjectRef(v *ListTestObjectsResponseBodyDataItemsTestObjectRef) *ListTestObjectsResponseBodyDataItems {
	s.TestObjectRef = v
	return s
}

func (s *ListTestObjectsResponseBodyDataItems) Validate() error {
	if s.Capabilities != nil {
		if err := s.Capabilities.Validate(); err != nil {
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

type ListTestObjectsResponseBodyDataItemsCapabilities struct {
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

func (s ListTestObjectsResponseBodyDataItemsCapabilities) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponseBodyDataItemsCapabilities) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) GetSupportsCaseGeneration() *bool {
	return s.SupportsCaseGeneration
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) GetSupportsConversationTesting() *bool {
	return s.SupportsConversationTesting
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) GetSupportsStructuredTesting() *bool {
	return s.SupportsStructuredTesting
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) SetObjectType(v string) *ListTestObjectsResponseBodyDataItemsCapabilities {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) SetSupportsCaseGeneration(v bool) *ListTestObjectsResponseBodyDataItemsCapabilities {
	s.SupportsCaseGeneration = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) SetSupportsConversationTesting(v bool) *ListTestObjectsResponseBodyDataItemsCapabilities {
	s.SupportsConversationTesting = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) SetSupportsStructuredTesting(v bool) *ListTestObjectsResponseBodyDataItemsCapabilities {
	s.SupportsStructuredTesting = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsCapabilities) Validate() error {
	return dara.Validate(s)
}

type ListTestObjectsResponseBodyDataItemsTestObjectRef struct {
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
	// 固定智能体快照的版本号。引用当前对象时省略。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s ListTestObjectsResponseBodyDataItemsTestObjectRef) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectsResponseBodyDataItemsTestObjectRef) GoString() string {
	return s.String()
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) GetDigest() *string {
	return s.Digest
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) GetId() *string {
	return s.Id
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) GetRefType() *string {
	return s.RefType
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) GetRevision() *int64 {
	return s.Revision
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) SetDigest(v string) *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	s.Digest = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) SetId(v string) *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	s.Id = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) SetObjectType(v string) *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	s.ObjectType = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) SetRefType(v string) *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	s.RefType = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) SetRevision(v int64) *ListTestObjectsResponseBodyDataItemsTestObjectRef {
	s.Revision = &v
	return s
}

func (s *ListTestObjectsResponseBodyDataItemsTestObjectRef) Validate() error {
	return dara.Validate(s)
}
