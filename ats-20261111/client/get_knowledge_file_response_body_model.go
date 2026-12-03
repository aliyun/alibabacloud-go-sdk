// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetKnowledgeFileResponseBodyData) *GetKnowledgeFileResponseBody
	GetData() *GetKnowledgeFileResponseBodyData
	SetRequestId(v string) *GetKnowledgeFileResponseBody
	GetRequestId() *string
}

type GetKnowledgeFileResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetKnowledgeFileResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetKnowledgeFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeFileResponseBody) GoString() string {
	return s.String()
}

func (s *GetKnowledgeFileResponseBody) GetData() *GetKnowledgeFileResponseBodyData {
	return s.Data
}

func (s *GetKnowledgeFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKnowledgeFileResponseBody) SetData(v *GetKnowledgeFileResponseBodyData) *GetKnowledgeFileResponseBody {
	s.Data = v
	return s
}

func (s *GetKnowledgeFileResponseBody) SetRequestId(v string) *GetKnowledgeFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKnowledgeFileResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeFileResponseBodyData struct {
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

func (s GetKnowledgeFileResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeFileResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetKnowledgeFileResponseBodyData) GetDigest() *string {
	return s.Digest
}

func (s *GetKnowledgeFileResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *GetKnowledgeFileResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetKnowledgeFileResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetKnowledgeFileResponseBodyData) GetParseStatus() *string {
	return s.ParseStatus
}

func (s *GetKnowledgeFileResponseBodyData) GetRelativePath() *string {
	return s.RelativePath
}

func (s *GetKnowledgeFileResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *GetKnowledgeFileResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetKnowledgeFileResponseBodyData) SetDigest(v string) *GetKnowledgeFileResponseBodyData {
	s.Digest = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetFileId(v string) *GetKnowledgeFileResponseBodyData {
	s.FileId = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetKnowledgeBaseId(v string) *GetKnowledgeFileResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetName(v string) *GetKnowledgeFileResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetParseStatus(v string) *GetKnowledgeFileResponseBodyData {
	s.ParseStatus = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetRelativePath(v string) *GetKnowledgeFileResponseBodyData {
	s.RelativePath = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetSizeBytes(v int64) *GetKnowledgeFileResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) SetStatus(v string) *GetKnowledgeFileResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetKnowledgeFileResponseBodyData) Validate() error {
	return dara.Validate(s)
}
