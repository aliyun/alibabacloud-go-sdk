// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGatewayLoggingResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EnableGatewayLoggingResponseBody
  GetCode() *string 
  SetMessage(v string) *EnableGatewayLoggingResponseBody
  GetMessage() *string 
  SetRequestId(v string) *EnableGatewayLoggingResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EnableGatewayLoggingResponseBody
  GetSuccess() *bool 
}

type EnableGatewayLoggingResponseBody struct {
  // The status code. A status code of 200 indicates that the request is successful.
  // 
  // example:
  // 
  // 200
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The message that is returned.
  // 
  // example:
  // 
  // successful
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // CAE39768-CE96-4E16-A9F7-1FF9AE8E3FBF
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the request was successful.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s EnableGatewayLoggingResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableGatewayLoggingResponseBody) GoString() string {
  return s.String()
}

func (s *EnableGatewayLoggingResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EnableGatewayLoggingResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EnableGatewayLoggingResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableGatewayLoggingResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EnableGatewayLoggingResponseBody) SetCode(v string) *EnableGatewayLoggingResponseBody {
  s.Code = &v
  return s
}

func (s *EnableGatewayLoggingResponseBody) SetMessage(v string) *EnableGatewayLoggingResponseBody {
  s.Message = &v
  return s
}

func (s *EnableGatewayLoggingResponseBody) SetRequestId(v string) *EnableGatewayLoggingResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableGatewayLoggingResponseBody) SetSuccess(v bool) *EnableGatewayLoggingResponseBody {
  s.Success = &v
  return s
}

func (s *EnableGatewayLoggingResponseBody) Validate() error {
  return dara.Validate(s)
}

