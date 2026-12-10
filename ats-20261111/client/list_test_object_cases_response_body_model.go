// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTestObjectCasesResponseBodyData) *ListTestObjectCasesResponseBody
	GetData() *ListTestObjectCasesResponseBodyData
	SetRequestId(v string) *ListTestObjectCasesResponseBody
	GetRequestId() *string
}

type ListTestObjectCasesResponseBody struct {
	// This parameter is required.
	Data *ListTestObjectCasesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListTestObjectCasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesResponseBody) GetData() *ListTestObjectCasesResponseBodyData {
	return s.Data
}

func (s *ListTestObjectCasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTestObjectCasesResponseBody) SetData(v *ListTestObjectCasesResponseBodyData) *ListTestObjectCasesResponseBody {
	s.Data = v
	return s
}

func (s *ListTestObjectCasesResponseBody) SetRequestId(v string) *ListTestObjectCasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTestObjectCasesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectCasesResponseBodyData struct {
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// This parameter is required.
	Items []*ListTestObjectCasesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 本页最多返回的条数，默认 20。
	//
	// This parameter is required.
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListTestObjectCasesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListTestObjectCasesResponseBodyData) GetItems() []*ListTestObjectCasesResponseBodyDataItems {
	return s.Items
}

func (s *ListTestObjectCasesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTestObjectCasesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTestObjectCasesResponseBodyData) SetHasMore(v bool) *ListTestObjectCasesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyData) SetItems(v []*ListTestObjectCasesResponseBodyDataItems) *ListTestObjectCasesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListTestObjectCasesResponseBodyData) SetMaxResults(v int32) *ListTestObjectCasesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyData) SetNextToken(v string) *ListTestObjectCasesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyData) Validate() error {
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

type ListTestObjectCasesResponseBodyDataItems struct {
	// 该固定用例版本的已验证引用。
	//
	// This parameter is required.
	CaseRef *ListTestObjectCasesResponseBodyDataItemsCaseRef `json:"CaseRef,omitempty" xml:"CaseRef,omitempty" type:"Struct"`
	// This parameter is required.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// This parameter is required.
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// This parameter is required.
	Priority *string `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// This parameter is required.
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListTestObjectCasesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesResponseBodyDataItems) GetCaseRef() *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	return s.CaseRef
}

func (s *ListTestObjectCasesResponseBodyDataItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListTestObjectCasesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListTestObjectCasesResponseBodyDataItems) GetPriority() *string {
	return s.Priority
}

func (s *ListTestObjectCasesResponseBodyDataItems) GetType() *string {
	return s.Type
}

func (s *ListTestObjectCasesResponseBodyDataItems) SetCaseRef(v *ListTestObjectCasesResponseBodyDataItemsCaseRef) *ListTestObjectCasesResponseBodyDataItems {
	s.CaseRef = v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItems) SetEnabled(v bool) *ListTestObjectCasesResponseBodyDataItems {
	s.Enabled = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItems) SetName(v string) *ListTestObjectCasesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItems) SetPriority(v string) *ListTestObjectCasesResponseBodyDataItems {
	s.Priority = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItems) SetType(v string) *ListTestObjectCasesResponseBodyDataItems {
	s.Type = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItems) Validate() error {
	if s.CaseRef != nil {
		if err := s.CaseRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTestObjectCasesResponseBodyDataItemsCaseRef struct {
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

func (s ListTestObjectCasesResponseBodyDataItemsCaseRef) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesResponseBodyDataItemsCaseRef) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetCaseId() *int64 {
	return s.CaseId
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetCaseVersion() *int64 {
	return s.CaseVersion
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetContentDigest() *string {
	return s.ContentDigest
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetGitCommit() *string {
	return s.GitCommit
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetGitPath() *string {
	return s.GitPath
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetCaseId(v int64) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.CaseId = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetCaseVersion(v int64) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.CaseVersion = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetContentDigest(v string) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.ContentDigest = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetGitCommit(v string) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.GitCommit = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetGitPath(v string) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.GitPath = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) SetWorkspaceId(v string) *ListTestObjectCasesResponseBodyDataItemsCaseRef {
	s.WorkspaceId = &v
	return s
}

func (s *ListTestObjectCasesResponseBodyDataItemsCaseRef) Validate() error {
	return dara.Validate(s)
}
