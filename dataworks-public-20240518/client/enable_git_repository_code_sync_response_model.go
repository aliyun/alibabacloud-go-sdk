// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGitRepositoryCodeSyncResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableGitRepositoryCodeSyncResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableGitRepositoryCodeSyncResponse
  GetStatusCode() *int32 
  SetBody(v *EnableGitRepositoryCodeSyncResponseBody) *EnableGitRepositoryCodeSyncResponse
  GetBody() *EnableGitRepositoryCodeSyncResponseBody 
}

type EnableGitRepositoryCodeSyncResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableGitRepositoryCodeSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableGitRepositoryCodeSyncResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableGitRepositoryCodeSyncResponse) GoString() string {
  return s.String()
}

func (s *EnableGitRepositoryCodeSyncResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableGitRepositoryCodeSyncResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableGitRepositoryCodeSyncResponse) GetBody() *EnableGitRepositoryCodeSyncResponseBody  {
  return s.Body
}

func (s *EnableGitRepositoryCodeSyncResponse) SetHeaders(v map[string]*string) *EnableGitRepositoryCodeSyncResponse {
  s.Headers = v
  return s
}

func (s *EnableGitRepositoryCodeSyncResponse) SetStatusCode(v int32) *EnableGitRepositoryCodeSyncResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableGitRepositoryCodeSyncResponse) SetBody(v *EnableGitRepositoryCodeSyncResponseBody) *EnableGitRepositoryCodeSyncResponse {
  s.Body = v
  return s
}

func (s *EnableGitRepositoryCodeSyncResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

