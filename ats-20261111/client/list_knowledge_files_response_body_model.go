// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKnowledgeFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListKnowledgeFilesResponseBodyData) *ListKnowledgeFilesResponseBody
	GetData() *ListKnowledgeFilesResponseBodyData
	SetRequestId(v string) *ListKnowledgeFilesResponseBody
	GetRequestId() *string
}

type ListKnowledgeFilesResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListKnowledgeFilesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListKnowledgeFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeFilesResponseBody) GoString() string {
	return s.String()
}

func (s *ListKnowledgeFilesResponseBody) GetData() *ListKnowledgeFilesResponseBodyData {
	return s.Data
}

func (s *ListKnowledgeFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListKnowledgeFilesResponseBody) SetData(v *ListKnowledgeFilesResponseBodyData) *ListKnowledgeFilesResponseBody {
	s.Data = v
	return s
}

func (s *ListKnowledgeFilesResponseBody) SetRequestId(v string) *ListKnowledgeFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListKnowledgeFilesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListKnowledgeFilesResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListKnowledgeFilesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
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

func (s ListKnowledgeFilesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeFilesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListKnowledgeFilesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListKnowledgeFilesResponseBodyData) GetItems() []*ListKnowledgeFilesResponseBodyDataItems {
	return s.Items
}

func (s *ListKnowledgeFilesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListKnowledgeFilesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListKnowledgeFilesResponseBodyData) SetHasMore(v bool) *ListKnowledgeFilesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyData) SetItems(v []*ListKnowledgeFilesResponseBodyDataItems) *ListKnowledgeFilesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListKnowledgeFilesResponseBodyData) SetMaxResults(v int32) *ListKnowledgeFilesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyData) SetNextToken(v string) *ListKnowledgeFilesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyData) Validate() error {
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

type ListKnowledgeFilesResponseBodyDataItems struct {
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 文件 ID。
	//
	// This parameter is required.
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
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 上传文件解析任务的状态。
	//
	// example:
	//
	// processing
	ParseStatus *string `json:"ParseStatus,omitempty" xml:"ParseStatus,omitempty"`
	// 相对路径。
	//
	// This parameter is required.
	//
	// example:
	//
	// regression/login.md
	RelativePath *string `json:"RelativePath,omitempty" xml:"RelativePath,omitempty"`
	// 内容大小，单位为字节。
	//
	// This parameter is required.
	//
	// example:
	//
	// 128
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListKnowledgeFilesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListKnowledgeFilesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetDigest() *string {
	return s.Digest
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetFileId() *string {
	return s.FileId
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetParseStatus() *string {
	return s.ParseStatus
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetRelativePath() *string {
	return s.RelativePath
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ListKnowledgeFilesResponseBodyDataItems) GetStatus() *string {
	return s.Status
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetDigest(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.Digest = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetFileId(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.FileId = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetKnowledgeBaseId(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetName(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetParseStatus(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.ParseStatus = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetRelativePath(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.RelativePath = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetSizeBytes(v int64) *ListKnowledgeFilesResponseBodyDataItems {
	s.SizeBytes = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) SetStatus(v string) *ListKnowledgeFilesResponseBodyDataItems {
	s.Status = &v
	return s
}

func (s *ListKnowledgeFilesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
