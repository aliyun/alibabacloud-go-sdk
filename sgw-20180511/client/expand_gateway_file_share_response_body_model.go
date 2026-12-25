// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayFileShareResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *ExpandGatewayFileShareResponseBody
  GetCode() *string 
  SetMessage(v string) *ExpandGatewayFileShareResponseBody
  GetMessage() *string 
  SetRequestId(v string) *ExpandGatewayFileShareResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExpandGatewayFileShareResponseBody
  GetSuccess() *bool 
  SetTaskId(v string) *ExpandGatewayFileShareResponseBody
  GetTaskId() *string 
}

type ExpandGatewayFileShareResponseBody struct {
  // The status code. The status code 200 indicates that the request was successful. Other status codes indicate that the request failed.
  // 
  // example:
  // 
  // 200
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The returned message.
  // 
  // example:
  // 
  // successful
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // 89398CFB-4EB6-4C7E-BB3C-EF213AC8****
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the request was successful. Valid values:
  // 
  // 	- true
  // 
  // 	- false
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
  // The task ID.
  // 
  // example:
  // 
  // t-0001xv7je357xv4s***
  TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ExpandGatewayFileShareResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayFileShareResponseBody) GoString() string {
  return s.String()
}

func (s *ExpandGatewayFileShareResponseBody) GetCode() *string  {
  return s.Code
}

func (s *ExpandGatewayFileShareResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *ExpandGatewayFileShareResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExpandGatewayFileShareResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExpandGatewayFileShareResponseBody) GetTaskId() *string  {
  return s.TaskId
}

func (s *ExpandGatewayFileShareResponseBody) SetCode(v string) *ExpandGatewayFileShareResponseBody {
  s.Code = &v
  return s
}

func (s *ExpandGatewayFileShareResponseBody) SetMessage(v string) *ExpandGatewayFileShareResponseBody {
  s.Message = &v
  return s
}

func (s *ExpandGatewayFileShareResponseBody) SetRequestId(v string) *ExpandGatewayFileShareResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExpandGatewayFileShareResponseBody) SetSuccess(v bool) *ExpandGatewayFileShareResponseBody {
  s.Success = &v
  return s
}

func (s *ExpandGatewayFileShareResponseBody) SetTaskId(v string) *ExpandGatewayFileShareResponseBody {
  s.TaskId = &v
  return s
}

func (s *ExpandGatewayFileShareResponseBody) Validate() error {
  return dara.Validate(s)
}

