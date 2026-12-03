// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKnowledgeBasesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListKnowledgeBasesResponseBodyData) *ListKnowledgeBasesResponseBody
	GetData() *ListKnowledgeBasesResponseBodyData
	SetRequestId(v string) *ListKnowledgeBasesResponseBody
	GetRequestId() *string
}

type ListKnowledgeBasesResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListKnowledgeBasesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListKnowledgeBasesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBody) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBody) GetData() *ListKnowledgeBasesResponseBodyData {
	return s.Data
}

func (s *ListKnowledgeBasesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListKnowledgeBasesResponseBody) SetData(v *ListKnowledgeBasesResponseBodyData) *ListKnowledgeBasesResponseBody {
	s.Data = v
	return s
}

func (s *ListKnowledgeBasesResponseBody) SetRequestId(v string) *ListKnowledgeBasesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeBasesResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListKnowledgeBasesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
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

func (s ListKnowledgeBasesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListKnowledgeBasesResponseBodyData) GetItems() []*ListKnowledgeBasesResponseBodyDataItems {
	return s.Items
}

func (s *ListKnowledgeBasesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListKnowledgeBasesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListKnowledgeBasesResponseBodyData) SetHasMore(v bool) *ListKnowledgeBasesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyData) SetItems(v []*ListKnowledgeBasesResponseBodyDataItems) *ListKnowledgeBasesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListKnowledgeBasesResponseBodyData) SetMaxResults(v int32) *ListKnowledgeBasesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyData) SetNextToken(v string) *ListKnowledgeBasesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyData) Validate() error {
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

type ListKnowledgeBasesResponseBodyDataItems struct {
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 文件数量。
	//
	// example:
	//
	// 1
	FileCount *int64 `json:"FileCount,omitempty" xml:"FileCount,omitempty"`
	// 知识库 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListKnowledgeBasesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeBasesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListKnowledgeBasesResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListKnowledgeBasesResponseBodyDataItems) GetFileCount() *int64 {
	return s.FileCount
}

func (s *ListKnowledgeBasesResponseBodyDataItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListKnowledgeBasesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListKnowledgeBasesResponseBodyDataItems) SetDescription(v string) *ListKnowledgeBasesResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyDataItems) SetFileCount(v int64) *ListKnowledgeBasesResponseBodyDataItems {
	s.FileCount = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyDataItems) SetKnowledgeBaseId(v string) *ListKnowledgeBasesResponseBodyDataItems {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyDataItems) SetName(v string) *ListKnowledgeBasesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListKnowledgeBasesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
