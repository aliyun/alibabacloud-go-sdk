// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileId(v string) *GetKnowledgeFileRequest
	GetFileId() *string
	SetWorkspaceId(v string) *GetKnowledgeFileRequest
	GetWorkspaceId() *string
}

type GetKnowledgeFileRequest struct {
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// e558484f-2726-5c7c-8d7f-917dec4c80eb
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetKnowledgeFileRequest) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeFileRequest) GoString() string {
	return s.String()
}

func (s *GetKnowledgeFileRequest) GetFileId() *string {
	return s.FileId
}

func (s *GetKnowledgeFileRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetKnowledgeFileRequest) SetFileId(v string) *GetKnowledgeFileRequest {
	s.FileId = &v
	return s
}

func (s *GetKnowledgeFileRequest) SetWorkspaceId(v string) *GetKnowledgeFileRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetKnowledgeFileRequest) Validate() error {
	return dara.Validate(s)
}
