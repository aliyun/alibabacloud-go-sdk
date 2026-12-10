// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectCaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetTestObjectCaseResponseBodyData) *GetTestObjectCaseResponseBody
	GetData() *GetTestObjectCaseResponseBodyData
	SetRequestId(v string) *GetTestObjectCaseResponseBody
	GetRequestId() *string
}

type GetTestObjectCaseResponseBody struct {
	// This parameter is required.
	Data *GetTestObjectCaseResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetTestObjectCaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponseBody) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponseBody) GetData() *GetTestObjectCaseResponseBodyData {
	return s.Data
}

func (s *GetTestObjectCaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTestObjectCaseResponseBody) SetData(v *GetTestObjectCaseResponseBodyData) *GetTestObjectCaseResponseBody {
	s.Data = v
	return s
}

func (s *GetTestObjectCaseResponseBody) SetRequestId(v string) *GetTestObjectCaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTestObjectCaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTestObjectCaseResponseBodyData struct {
	// 该固定用例版本的已验证引用。
	//
	// This parameter is required.
	CaseRef *GetTestObjectCaseResponseBodyDataCaseRef `json:"CaseRef,omitempty" xml:"CaseRef,omitempty" type:"Struct"`
	// This parameter is required.
	Content *GetTestObjectCaseResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Struct"`
	// This parameter is required.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 该固定版本已记录的功能设计关联，空数组表示无可见关联。
	//
	// This parameter is required.
	DesignFeatures []*GetTestObjectCaseResponseBodyDataDesignFeatures `json:"DesignFeatures,omitempty" xml:"DesignFeatures,omitempty" type:"Repeated"`
	// This parameter is required.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// This parameter is required.
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// This parameter is required.
	Priority *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// This parameter is required.
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetTestObjectCaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponseBodyData) GetCaseRef() *GetTestObjectCaseResponseBodyDataCaseRef {
	return s.CaseRef
}

func (s *GetTestObjectCaseResponseBodyData) GetContent() *GetTestObjectCaseResponseBodyDataContent {
	return s.Content
}

func (s *GetTestObjectCaseResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetTestObjectCaseResponseBodyData) GetDesignFeatures() []*GetTestObjectCaseResponseBodyDataDesignFeatures {
	return s.DesignFeatures
}

func (s *GetTestObjectCaseResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetTestObjectCaseResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetTestObjectCaseResponseBodyData) GetPriority() *string {
	return s.Priority
}

func (s *GetTestObjectCaseResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetTestObjectCaseResponseBodyData) SetCaseRef(v *GetTestObjectCaseResponseBodyDataCaseRef) *GetTestObjectCaseResponseBodyData {
	s.CaseRef = v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetContent(v *GetTestObjectCaseResponseBodyDataContent) *GetTestObjectCaseResponseBodyData {
	s.Content = v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetDescription(v string) *GetTestObjectCaseResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetDesignFeatures(v []*GetTestObjectCaseResponseBodyDataDesignFeatures) *GetTestObjectCaseResponseBodyData {
	s.DesignFeatures = v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetEnabled(v bool) *GetTestObjectCaseResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetName(v string) *GetTestObjectCaseResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetPriority(v string) *GetTestObjectCaseResponseBodyData {
	s.Priority = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) SetType(v string) *GetTestObjectCaseResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyData) Validate() error {
	if s.CaseRef != nil {
		if err := s.CaseRef.Validate(); err != nil {
			return err
		}
	}
	if s.Content != nil {
		if err := s.Content.Validate(); err != nil {
			return err
		}
	}
	if s.DesignFeatures != nil {
		for _, item := range s.DesignFeatures {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTestObjectCaseResponseBodyDataCaseRef struct {
	// 对象管理用例的数值 ID。
	//
	// This parameter is required.
	CaseId *int64 `json:"CaseId,omitempty" xml:"CaseId,omitempty"`
	// 不可变用例版本号。
	//
	// This parameter is required.
	CaseVersion *int64 `json:"CaseVersion,omitempty" xml:"CaseVersion,omitempty"`
	// 该用例版本的 SHA-256 内容摘要。
	//
	// This parameter is required.
	ContentDigest *string `json:"ContentDigest,omitempty" xml:"ContentDigest,omitempty"`
	// 保存用例正文的固定 Git 提交。
	//
	// This parameter is required.
	GitCommit *string `json:"GitCommit,omitempty" xml:"GitCommit,omitempty"`
	// This parameter is required.
	GitPath *string `json:"GitPath,omitempty" xml:"GitPath,omitempty"`
	// 已授权工作空间 UUID。
	//
	// This parameter is required.
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetTestObjectCaseResponseBodyDataCaseRef) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponseBodyDataCaseRef) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetCaseId() *int64 {
	return s.CaseId
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetCaseVersion() *int64 {
	return s.CaseVersion
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetContentDigest() *string {
	return s.ContentDigest
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetGitCommit() *string {
	return s.GitCommit
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetGitPath() *string {
	return s.GitPath
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetCaseId(v int64) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.CaseId = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetCaseVersion(v int64) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.CaseVersion = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetContentDigest(v string) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.ContentDigest = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetGitCommit(v string) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.GitCommit = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetGitPath(v string) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.GitPath = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) SetWorkspaceId(v string) *GetTestObjectCaseResponseBodyDataCaseRef {
	s.WorkspaceId = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataCaseRef) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectCaseResponseBodyDataContent struct {
	Expect interface{} `json:"Expect,omitempty" xml:"Expect,omitempty"`
	Input  interface{} `json:"Input,omitempty" xml:"Input,omitempty"`
	// This parameter is required.
	Parameters map[string]interface{} `json:"Parameters,omitempty" xml:"Parameters,omitempty"`
	// 用例正文内的相对脚本引用。
	//
	// This parameter is required.
	ScriptRefs []*string `json:"ScriptRefs,omitempty" xml:"ScriptRefs,omitempty" type:"Repeated"`
	// This parameter is required.
	Steps []map[string]interface{} `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
	// This parameter is required.
	UnitTests []map[string]interface{} `json:"UnitTests,omitempty" xml:"UnitTests,omitempty" type:"Repeated"`
}

func (s GetTestObjectCaseResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetExpect() interface{} {
	return s.Expect
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetInput() interface{} {
	return s.Input
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetScriptRefs() []*string {
	return s.ScriptRefs
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetSteps() []map[string]interface{} {
	return s.Steps
}

func (s *GetTestObjectCaseResponseBodyDataContent) GetUnitTests() []map[string]interface{} {
	return s.UnitTests
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetExpect(v interface{}) *GetTestObjectCaseResponseBodyDataContent {
	s.Expect = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetInput(v interface{}) *GetTestObjectCaseResponseBodyDataContent {
	s.Input = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetParameters(v map[string]interface{}) *GetTestObjectCaseResponseBodyDataContent {
	s.Parameters = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetScriptRefs(v []*string) *GetTestObjectCaseResponseBodyDataContent {
	s.ScriptRefs = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetSteps(v []map[string]interface{}) *GetTestObjectCaseResponseBodyDataContent {
	s.Steps = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) SetUnitTests(v []map[string]interface{}) *GetTestObjectCaseResponseBodyDataContent {
	s.UnitTests = v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataContent) Validate() error {
	return dara.Validate(s)
}

type GetTestObjectCaseResponseBodyDataDesignFeatures struct {
	// 功能目前所在的模块，归档时省略。
	CurrentModuleId *string `json:"CurrentModuleId,omitempty" xml:"CurrentModuleId,omitempty"`
	// 功能目录中的真实功能 UUID。
	//
	// This parameter is required.
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 用例版本与功能的显式关联来源。
	//
	// This parameter is required.
	RelationSource *string `json:"RelationSource,omitempty" xml:"RelationSource,omitempty"`
}

func (s GetTestObjectCaseResponseBodyDataDesignFeatures) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectCaseResponseBodyDataDesignFeatures) GoString() string {
	return s.String()
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) GetCurrentModuleId() *string {
	return s.CurrentModuleId
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) GetFeatureId() *string {
	return s.FeatureId
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) GetRelationSource() *string {
	return s.RelationSource
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) SetCurrentModuleId(v string) *GetTestObjectCaseResponseBodyDataDesignFeatures {
	s.CurrentModuleId = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) SetFeatureId(v string) *GetTestObjectCaseResponseBodyDataDesignFeatures {
	s.FeatureId = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) SetRelationSource(v string) *GetTestObjectCaseResponseBodyDataDesignFeatures {
	s.RelationSource = &v
	return s
}

func (s *GetTestObjectCaseResponseBodyDataDesignFeatures) Validate() error {
	return dara.Validate(s)
}
