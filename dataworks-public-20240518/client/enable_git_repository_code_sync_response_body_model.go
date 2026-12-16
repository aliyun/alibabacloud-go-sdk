// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGitRepositoryCodeSyncResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableGitRepositoryCodeSyncResponseBody
  GetRequestId() *string 
}

type EnableGitRepositoryCodeSyncResponseBody struct {
  // The request ID.
  // 
  // example:
  // 
  // request-id
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s EnableGitRepositoryCodeSyncResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableGitRepositoryCodeSyncResponseBody) GoString() string {
  return s.String()
}

func (s *EnableGitRepositoryCodeSyncResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableGitRepositoryCodeSyncResponseBody) SetRequestId(v string) *EnableGitRepositoryCodeSyncResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableGitRepositoryCodeSyncResponseBody) Validate() error {
  return dara.Validate(s)
}

