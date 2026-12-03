// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateKnowledgeFileResponseBodyData) *CreateKnowledgeFileResponseBody
	GetData() *CreateKnowledgeFileResponseBodyData
	SetRequestId(v string) *CreateKnowledgeFileResponseBody
	GetRequestId() *string
}

type CreateKnowledgeFileResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	Data *CreateKnowledgeFileResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateKnowledgeFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeFileResponseBody) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeFileResponseBody) GetData() *CreateKnowledgeFileResponseBodyData {
	return s.Data
}

func (s *CreateKnowledgeFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateKnowledgeFileResponseBody) SetData(v *CreateKnowledgeFileResponseBodyData) *CreateKnowledgeFileResponseBody {
	s.Data = v
	return s
}

func (s *CreateKnowledgeFileResponseBody) SetRequestId(v string) *CreateKnowledgeFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateKnowledgeFileResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeFileResponseBodyData struct {
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 文件 ID。
	//
	// example:
	//
	// e558484f-2726-5c7c-8d7f-917dec4c80eb
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// 知识库 ID。
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// 名称。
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
	// example:
	//
	// regression/login.md
	RelativePath *string `json:"RelativePath,omitempty" xml:"RelativePath,omitempty"`
	// 内容大小，单位为字节。
	//
	// example:
	//
	// 128
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateKnowledgeFileResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeFileResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeFileResponseBodyData) GetDigest() *string {
	return s.Digest
}

func (s *CreateKnowledgeFileResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *CreateKnowledgeFileResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CreateKnowledgeFileResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeFileResponseBodyData) GetParseStatus() *string {
	return s.ParseStatus
}

func (s *CreateKnowledgeFileResponseBodyData) GetRelativePath() *string {
	return s.RelativePath
}

func (s *CreateKnowledgeFileResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateKnowledgeFileResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CreateKnowledgeFileResponseBodyData) SetDigest(v string) *CreateKnowledgeFileResponseBodyData {
	s.Digest = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetFileId(v string) *CreateKnowledgeFileResponseBodyData {
	s.FileId = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetKnowledgeBaseId(v string) *CreateKnowledgeFileResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetName(v string) *CreateKnowledgeFileResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetParseStatus(v string) *CreateKnowledgeFileResponseBodyData {
	s.ParseStatus = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetRelativePath(v string) *CreateKnowledgeFileResponseBodyData {
	s.RelativePath = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetSizeBytes(v int64) *CreateKnowledgeFileResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) SetStatus(v string) *CreateKnowledgeFileResponseBodyData {
	s.Status = &v
	return s
}

func (s *CreateKnowledgeFileResponseBodyData) Validate() error {
	return dara.Validate(s)
}
