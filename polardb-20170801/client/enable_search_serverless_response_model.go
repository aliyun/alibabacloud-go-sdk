// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSearchServerlessResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableSearchServerlessResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableSearchServerlessResponse
  GetStatusCode() *int32 
  SetBody(v *EnableSearchServerlessResponseBody) *EnableSearchServerlessResponse
  GetBody() *EnableSearchServerlessResponseBody 
}

type EnableSearchServerlessResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableSearchServerlessResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableSearchServerlessResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableSearchServerlessResponse) GoString() string {
  return s.String()
}

func (s *EnableSearchServerlessResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableSearchServerlessResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableSearchServerlessResponse) GetBody() *EnableSearchServerlessResponseBody  {
  return s.Body
}

func (s *EnableSearchServerlessResponse) SetHeaders(v map[string]*string) *EnableSearchServerlessResponse {
  s.Headers = v
  return s
}

func (s *EnableSearchServerlessResponse) SetStatusCode(v int32) *EnableSearchServerlessResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableSearchServerlessResponse) SetBody(v *EnableSearchServerlessResponseBody) *EnableSearchServerlessResponse {
  s.Body = v
  return s
}

func (s *EnableSearchServerlessResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

