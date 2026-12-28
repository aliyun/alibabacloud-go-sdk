// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSnapshotWarmupResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableSnapshotWarmupResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableSnapshotWarmupResponse
  GetStatusCode() *int32 
  SetBody(v *EnableSnapshotWarmupResponseBody) *EnableSnapshotWarmupResponse
  GetBody() *EnableSnapshotWarmupResponseBody 
}

type EnableSnapshotWarmupResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableSnapshotWarmupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableSnapshotWarmupResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableSnapshotWarmupResponse) GoString() string {
  return s.String()
}

func (s *EnableSnapshotWarmupResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableSnapshotWarmupResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableSnapshotWarmupResponse) GetBody() *EnableSnapshotWarmupResponseBody  {
  return s.Body
}

func (s *EnableSnapshotWarmupResponse) SetHeaders(v map[string]*string) *EnableSnapshotWarmupResponse {
  s.Headers = v
  return s
}

func (s *EnableSnapshotWarmupResponse) SetStatusCode(v int32) *EnableSnapshotWarmupResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableSnapshotWarmupResponse) SetBody(v *EnableSnapshotWarmupResponseBody) *EnableSnapshotWarmupResponse {
  s.Body = v
  return s
}

func (s *EnableSnapshotWarmupResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

