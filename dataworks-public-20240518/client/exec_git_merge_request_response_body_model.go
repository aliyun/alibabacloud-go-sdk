// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecGitMergeRequestResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *ExecGitMergeRequestResponseBody
  GetRequestId() *string 
}

type ExecGitMergeRequestResponseBody struct {
  // The request identifier.
  // 
  // example:
  // 
  // request-id
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ExecGitMergeRequestResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExecGitMergeRequestResponseBody) GoString() string {
  return s.String()
}

func (s *ExecGitMergeRequestResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExecGitMergeRequestResponseBody) SetRequestId(v string) *ExecGitMergeRequestResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExecGitMergeRequestResponseBody) Validate() error {
  return dara.Validate(s)
}

