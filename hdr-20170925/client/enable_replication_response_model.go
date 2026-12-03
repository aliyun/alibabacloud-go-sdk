// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableReplicationResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableReplicationResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableReplicationResponse
  GetStatusCode() *int32 
  SetBody(v *EnableReplicationResponseBody) *EnableReplicationResponse
  GetBody() *EnableReplicationResponseBody 
}

type EnableReplicationResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableReplicationResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableReplicationResponse) GoString() string {
  return s.String()
}

func (s *EnableReplicationResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableReplicationResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableReplicationResponse) GetBody() *EnableReplicationResponseBody  {
  return s.Body
}

func (s *EnableReplicationResponse) SetHeaders(v map[string]*string) *EnableReplicationResponse {
  s.Headers = v
  return s
}

func (s *EnableReplicationResponse) SetStatusCode(v int32) *EnableReplicationResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableReplicationResponse) SetBody(v *EnableReplicationResponseBody) *EnableReplicationResponse {
  s.Body = v
  return s
}

func (s *EnableReplicationResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

