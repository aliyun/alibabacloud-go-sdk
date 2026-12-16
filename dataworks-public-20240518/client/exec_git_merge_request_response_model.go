// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecGitMergeRequestResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExecGitMergeRequestResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExecGitMergeRequestResponse
  GetStatusCode() *int32 
  SetBody(v *ExecGitMergeRequestResponseBody) *ExecGitMergeRequestResponse
  GetBody() *ExecGitMergeRequestResponseBody 
}

type ExecGitMergeRequestResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExecGitMergeRequestResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExecGitMergeRequestResponse) String() string {
  return dara.Prettify(s)
}

func (s ExecGitMergeRequestResponse) GoString() string {
  return s.String()
}

func (s *ExecGitMergeRequestResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExecGitMergeRequestResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExecGitMergeRequestResponse) GetBody() *ExecGitMergeRequestResponseBody  {
  return s.Body
}

func (s *ExecGitMergeRequestResponse) SetHeaders(v map[string]*string) *ExecGitMergeRequestResponse {
  s.Headers = v
  return s
}

func (s *ExecGitMergeRequestResponse) SetStatusCode(v int32) *ExecGitMergeRequestResponse {
  s.StatusCode = &v
  return s
}

func (s *ExecGitMergeRequestResponse) SetBody(v *ExecGitMergeRequestResponseBody) *ExecGitMergeRequestResponse {
  s.Body = v
  return s
}

func (s *ExecGitMergeRequestResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

