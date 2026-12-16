// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitRepositoryLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGitRepositoryId(v string) *GetGitRepositoryLogRequest
	GetGitRepositoryId() *string
	SetLength(v int32) *GetGitRepositoryLogRequest
	GetLength() *int32
	SetOffset(v int64) *GetGitRepositoryLogRequest
	GetOffset() *int64
	SetProjectId(v int64) *GetGitRepositoryLogRequest
	GetProjectId() *int64
}

type GetGitRepositoryLogRequest struct {
	// The Git repository configuration ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The number of bytes to read, up to 256 KB.
	//
	// example:
	//
	// 1
	Length *int32 `json:"Length,omitempty" xml:"Length,omitempty"`
	// The starting byte offset.
	//
	// example:
	//
	// 1
	Offset *int64 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The workspace ID, used for execution context and permission validation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s GetGitRepositoryLogRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryLogRequest) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryLogRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *GetGitRepositoryLogRequest) GetLength() *int32 {
	return s.Length
}

func (s *GetGitRepositoryLogRequest) GetOffset() *int64 {
	return s.Offset
}

func (s *GetGitRepositoryLogRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetGitRepositoryLogRequest) SetGitRepositoryId(v string) *GetGitRepositoryLogRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *GetGitRepositoryLogRequest) SetLength(v int32) *GetGitRepositoryLogRequest {
	s.Length = &v
	return s
}

func (s *GetGitRepositoryLogRequest) SetOffset(v int64) *GetGitRepositoryLogRequest {
	s.Offset = &v
	return s
}

func (s *GetGitRepositoryLogRequest) SetProjectId(v int64) *GetGitRepositoryLogRequest {
	s.ProjectId = &v
	return s
}

func (s *GetGitRepositoryLogRequest) Validate() error {
	return dara.Validate(s)
}
