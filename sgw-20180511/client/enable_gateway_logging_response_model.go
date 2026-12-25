// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGatewayLoggingResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableGatewayLoggingResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableGatewayLoggingResponse
  GetStatusCode() *int32 
  SetBody(v *EnableGatewayLoggingResponseBody) *EnableGatewayLoggingResponse
  GetBody() *EnableGatewayLoggingResponseBody 
}

type EnableGatewayLoggingResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableGatewayLoggingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableGatewayLoggingResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableGatewayLoggingResponse) GoString() string {
  return s.String()
}

func (s *EnableGatewayLoggingResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableGatewayLoggingResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableGatewayLoggingResponse) GetBody() *EnableGatewayLoggingResponseBody  {
  return s.Body
}

func (s *EnableGatewayLoggingResponse) SetHeaders(v map[string]*string) *EnableGatewayLoggingResponse {
  s.Headers = v
  return s
}

func (s *EnableGatewayLoggingResponse) SetStatusCode(v int32) *EnableGatewayLoggingResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableGatewayLoggingResponse) SetBody(v *EnableGatewayLoggingResponseBody) *EnableGatewayLoggingResponse {
  s.Body = v
  return s
}

func (s *EnableGatewayLoggingResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

