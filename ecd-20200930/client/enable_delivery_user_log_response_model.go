// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableDeliveryUserLogResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EnableDeliveryUserLogResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EnableDeliveryUserLogResponse
  GetStatusCode() *int32 
  SetBody(v *EnableDeliveryUserLogResponseBody) *EnableDeliveryUserLogResponse
  GetBody() *EnableDeliveryUserLogResponseBody 
}

type EnableDeliveryUserLogResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EnableDeliveryUserLogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EnableDeliveryUserLogResponse) String() string {
  return dara.Prettify(s)
}

func (s EnableDeliveryUserLogResponse) GoString() string {
  return s.String()
}

func (s *EnableDeliveryUserLogResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EnableDeliveryUserLogResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EnableDeliveryUserLogResponse) GetBody() *EnableDeliveryUserLogResponseBody  {
  return s.Body
}

func (s *EnableDeliveryUserLogResponse) SetHeaders(v map[string]*string) *EnableDeliveryUserLogResponse {
  s.Headers = v
  return s
}

func (s *EnableDeliveryUserLogResponse) SetStatusCode(v int32) *EnableDeliveryUserLogResponse {
  s.StatusCode = &v
  return s
}

func (s *EnableDeliveryUserLogResponse) SetBody(v *EnableDeliveryUserLogResponseBody) *EnableDeliveryUserLogResponse {
  s.Body = v
  return s
}

func (s *EnableDeliveryUserLogResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

