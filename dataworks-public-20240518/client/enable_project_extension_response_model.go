// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableProjectExtensionResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableProjectExtensionResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableProjectExtensionResponse
  GetStatusCode() *int32 
  SetBody(v *EnableProjectExtensionResponseBody) *EnableProjectExtensionResponse
  GetBody() *EnableProjectExtensionResponseBody 
}

type EnableProjectExtensionResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableProjectExtensionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableProjectExtensionResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableProjectExtensionResponse) GoString() string {
  return s.String()
}

func (s *EnableProjectExtensionResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableProjectExtensionResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableProjectExtensionResponse) GetBody() *EnableProjectExtensionResponseBody  {
  return s.Body
}

func (s *EnableProjectExtensionResponse) SetHeaders(v map[string]*string) *EnableProjectExtensionResponse {
  s.Headers = v
  return s
}

func (s *EnableProjectExtensionResponse) SetStatusCode(v int32) *EnableProjectExtensionResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableProjectExtensionResponse) SetBody(v *EnableProjectExtensionResponseBody) *EnableProjectExtensionResponse {
  s.Body = v
  return s
}

func (s *EnableProjectExtensionResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

