// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayFileShareResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExpandGatewayFileShareResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExpandGatewayFileShareResponse
  GetStatusCode() *int32 
  SetBody(v *ExpandGatewayFileShareResponseBody) *ExpandGatewayFileShareResponse
  GetBody() *ExpandGatewayFileShareResponseBody 
}

type ExpandGatewayFileShareResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExpandGatewayFileShareResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExpandGatewayFileShareResponse) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayFileShareResponse) GoString() string {
  return s.String()
}

func (s *ExpandGatewayFileShareResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExpandGatewayFileShareResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExpandGatewayFileShareResponse) GetBody() *ExpandGatewayFileShareResponseBody  {
  return s.Body
}

func (s *ExpandGatewayFileShareResponse) SetHeaders(v map[string]*string) *ExpandGatewayFileShareResponse {
  s.Headers = v
  return s
}

func (s *ExpandGatewayFileShareResponse) SetStatusCode(v int32) *ExpandGatewayFileShareResponse {
  s.StatusCode = &v
  return s
}

func (s *ExpandGatewayFileShareResponse) SetBody(v *ExpandGatewayFileShareResponseBody) *ExpandGatewayFileShareResponse {
  s.Body = v
  return s
}

func (s *ExpandGatewayFileShareResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

