// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEkycMinVerifyResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EkycMinVerifyResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EkycMinVerifyResponse
  GetStatusCode() *int32 
  SetBody(v *EkycMinVerifyResponseBody) *EkycMinVerifyResponse
  GetBody() *EkycMinVerifyResponseBody 
}

type EkycMinVerifyResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EkycMinVerifyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EkycMinVerifyResponse) String() string {
  return dara.Prettify(s)
}

func (s EkycMinVerifyResponse) GoString() string {
  return s.String()
}

func (s *EkycMinVerifyResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EkycMinVerifyResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EkycMinVerifyResponse) GetBody() *EkycMinVerifyResponseBody  {
  return s.Body
}

func (s *EkycMinVerifyResponse) SetHeaders(v map[string]*string) *EkycMinVerifyResponse {
  s.Headers = v
  return s
}

func (s *EkycMinVerifyResponse) SetStatusCode(v int32) *EkycMinVerifyResponse {
  s.StatusCode = &v
  return s
}

func (s *EkycMinVerifyResponse) SetBody(v *EkycMinVerifyResponseBody) *EkycMinVerifyResponse {
  s.Body = v
  return s
}

func (s *EkycMinVerifyResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

