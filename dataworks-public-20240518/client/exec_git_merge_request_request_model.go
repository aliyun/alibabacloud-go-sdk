// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecGitMergeRequestRequest interface {
  dara.Model
  String() string
  GoString() string
  SetGitRepositoryId(v string) *ExecGitMergeRequestRequest
  GetGitRepositoryId() *string 
  SetId(v string) *ExecGitMergeRequestRequest
  GetId() *string 
  SetProjectId(v int64) *ExecGitMergeRequestRequest
  GetProjectId() *int64 
}

type ExecGitMergeRequestRequest struct {
  // The repository configuration identifier of the merge request.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 8b723a9e8bd443af920b77e39aeb4f63
  GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
  // The resource identifier.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // example
  Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
  // The workspace identifier used for execution context and permission validation.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 12345
  ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ExecGitMergeRequestRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecGitMergeRequestRequest) GoString() string {
  return s.String()
}

func (s *ExecGitMergeRequestRequest) GetGitRepositoryId() *string  {
  return s.GitRepositoryId
}

func (s *ExecGitMergeRequestRequest) GetId() *string  {
  return s.Id
}

func (s *ExecGitMergeRequestRequest) GetProjectId() *int64  {
  return s.ProjectId
}

func (s *ExecGitMergeRequestRequest) SetGitRepositoryId(v string) *ExecGitMergeRequestRequest {
  s.GitRepositoryId = &v
  return s
}

func (s *ExecGitMergeRequestRequest) SetId(v string) *ExecGitMergeRequestRequest {
  s.Id = &v
  return s
}

func (s *ExecGitMergeRequestRequest) SetProjectId(v int64) *ExecGitMergeRequestRequest {
  s.ProjectId = &v
  return s
}

func (s *ExecGitMergeRequestRequest) Validate() error {
  return dara.Validate(s)
}

