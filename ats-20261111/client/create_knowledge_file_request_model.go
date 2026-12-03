// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateKnowledgeFileRequest
	GetClientToken() *string
	SetKnowledgeBaseId(v string) *CreateKnowledgeFileRequest
	GetKnowledgeBaseId() *string
	SetRelativePath(v string) *CreateKnowledgeFileRequest
	GetRelativePath() *string
	SetUploadId(v string) *CreateKnowledgeFileRequest
	GetUploadId() *string
	SetWorkspaceId(v string) *CreateKnowledgeFileRequest
	GetWorkspaceId() *string
}

type CreateKnowledgeFileRequest struct {
	// 同一逻辑请求重试保持不变
	//
	// This parameter is required.
	//
	// example:
	//
	// login-regression-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// bb8ffd40-5fad-5833-872b-13cd89778b3e
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// 库内相对路径
	//
	// This parameter is required.
	//
	// example:
	//
	// regression/login.md
	RelativePath *string `json:"RelativePath,omitempty" xml:"RelativePath,omitempty"`
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateKnowledgeFileRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeFileRequest) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeFileRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateKnowledgeFileRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CreateKnowledgeFileRequest) GetRelativePath() *string {
	return s.RelativePath
}

func (s *CreateKnowledgeFileRequest) GetUploadId() *string {
	return s.UploadId
}

func (s *CreateKnowledgeFileRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateKnowledgeFileRequest) SetClientToken(v string) *CreateKnowledgeFileRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateKnowledgeFileRequest) SetKnowledgeBaseId(v string) *CreateKnowledgeFileRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CreateKnowledgeFileRequest) SetRelativePath(v string) *CreateKnowledgeFileRequest {
	s.RelativePath = &v
	return s
}

func (s *CreateKnowledgeFileRequest) SetUploadId(v string) *CreateKnowledgeFileRequest {
	s.UploadId = &v
	return s
}

func (s *CreateKnowledgeFileRequest) SetWorkspaceId(v string) *CreateKnowledgeFileRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateKnowledgeFileRequest) Validate() error {
	return dara.Validate(s)
}
