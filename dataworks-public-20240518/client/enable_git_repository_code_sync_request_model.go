// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGitRepositoryCodeSyncRequest interface {
  dara.Model
  String() string
  GoString() string
  SetId(v string) *EnableGitRepositoryCodeSyncRequest
  GetId() *string 
  SetProjectId(v int64) *EnableGitRepositoryCodeSyncRequest
  GetProjectId() *int64 
}

type EnableGitRepositoryCodeSyncRequest struct {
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

func (s EnableGitRepositoryCodeSyncRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableGitRepositoryCodeSyncRequest) GoString() string {
  return s.String()
}

func (s *EnableGitRepositoryCodeSyncRequest) GetId() *string  {
  return s.Id
}

func (s *EnableGitRepositoryCodeSyncRequest) GetProjectId() *int64  {
  return s.ProjectId
}

func (s *EnableGitRepositoryCodeSyncRequest) SetId(v string) *EnableGitRepositoryCodeSyncRequest {
  s.Id = &v
  return s
}

func (s *EnableGitRepositoryCodeSyncRequest) SetProjectId(v int64) *EnableGitRepositoryCodeSyncRequest {
  s.ProjectId = &v
  return s
}

func (s *EnableGitRepositoryCodeSyncRequest) Validate() error {
  return dara.Validate(s)
}

