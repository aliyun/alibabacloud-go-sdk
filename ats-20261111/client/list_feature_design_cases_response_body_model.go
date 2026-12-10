// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureDesignCasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListFeatureDesignCasesResponseBodyData) *ListFeatureDesignCasesResponseBody
	GetData() *ListFeatureDesignCasesResponseBodyData
	SetRequestId(v string) *ListFeatureDesignCasesResponseBody
	GetRequestId() *string
}

type ListFeatureDesignCasesResponseBody struct {
	// This parameter is required.
	Data *ListFeatureDesignCasesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListFeatureDesignCasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesResponseBody) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesResponseBody) GetData() *ListFeatureDesignCasesResponseBodyData {
	return s.Data
}

func (s *ListFeatureDesignCasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFeatureDesignCasesResponseBody) SetData(v *ListFeatureDesignCasesResponseBodyData) *ListFeatureDesignCasesResponseBody {
	s.Data = v
	return s
}

func (s *ListFeatureDesignCasesResponseBody) SetRequestId(v string) *ListFeatureDesignCasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeatureDesignCasesResponseBodyData struct {
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// This parameter is required.
	Items []*ListFeatureDesignCasesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 本页最多返回的条数，默认 20。
	//
	// This parameter is required.
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListFeatureDesignCasesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListFeatureDesignCasesResponseBodyData) GetItems() []*ListFeatureDesignCasesResponseBodyDataItems {
	return s.Items
}

func (s *ListFeatureDesignCasesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureDesignCasesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureDesignCasesResponseBodyData) SetHasMore(v bool) *ListFeatureDesignCasesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyData) SetItems(v []*ListFeatureDesignCasesResponseBodyDataItems) *ListFeatureDesignCasesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyData) SetMaxResults(v int32) *ListFeatureDesignCasesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyData) SetNextToken(v string) *ListFeatureDesignCasesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyData) Validate() error {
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

type ListFeatureDesignCasesResponseBodyDataItems struct {
	// 该固定用例版本的已验证引用。
	//
	// This parameter is required.
	CaseRef *ListFeatureDesignCasesResponseBodyDataItemsCaseRef `json:"CaseRef,omitempty" xml:"CaseRef,omitempty" type:"Struct"`
	// This parameter is required.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// 功能目录中的真实功能 UUID。
	//
	// This parameter is required.
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// This parameter is required.
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// This parameter is required.
	Priority *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// 用例版本与功能的显式关联来源。
	//
	// This parameter is required.
	RelationSource *string `json:"RelationSource,omitempty" xml:"RelationSource,omitempty"`
	// This parameter is required.
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListFeatureDesignCasesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetCaseRef() *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	return s.CaseRef
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetPriority() *string {
	return s.Priority
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetRelationSource() *string {
	return s.RelationSource
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) GetType() *string {
	return s.Type
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetCaseRef(v *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) *ListFeatureDesignCasesResponseBodyDataItems {
	s.CaseRef = v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetEnabled(v bool) *ListFeatureDesignCasesResponseBodyDataItems {
	s.Enabled = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetFeatureId(v string) *ListFeatureDesignCasesResponseBodyDataItems {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetName(v string) *ListFeatureDesignCasesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetPriority(v string) *ListFeatureDesignCasesResponseBodyDataItems {
	s.Priority = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetRelationSource(v string) *ListFeatureDesignCasesResponseBodyDataItems {
	s.RelationSource = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) SetType(v string) *ListFeatureDesignCasesResponseBodyDataItems {
	s.Type = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItems) Validate() error {
	if s.CaseRef != nil {
		if err := s.CaseRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeatureDesignCasesResponseBodyDataItemsCaseRef struct {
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

func (s ListFeatureDesignCasesResponseBodyDataItemsCaseRef) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetCaseId() *int64 {
	return s.CaseId
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetCaseVersion() *int64 {
	return s.CaseVersion
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetContentDigest() *string {
	return s.ContentDigest
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetGitCommit() *string {
	return s.GitCommit
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetGitPath() *string {
	return s.GitPath
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetCaseId(v int64) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.CaseId = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetCaseVersion(v int64) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.CaseVersion = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetContentDigest(v string) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.ContentDigest = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetGitCommit(v string) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.GitCommit = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetGitPath(v string) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.GitPath = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) SetWorkspaceId(v string) *ListFeatureDesignCasesResponseBodyDataItemsCaseRef {
	s.WorkspaceId = &v
	return s
}

func (s *ListFeatureDesignCasesResponseBodyDataItemsCaseRef) Validate() error {
	return dara.Validate(s)
}
