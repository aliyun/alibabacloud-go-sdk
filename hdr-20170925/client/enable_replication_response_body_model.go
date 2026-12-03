// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableReplicationResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EnableReplicationResponseBody
  GetCode() *string 
  SetMessage(v string) *EnableReplicationResponseBody
  GetMessage() *string 
  SetRequestId(v string) *EnableReplicationResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EnableReplicationResponseBody
  GetSuccess() *bool 
}

type EnableReplicationResponseBody struct {
  // The API status code or POP error code. Valid values: 2xx: Success. 3xx: Redirection. 4xx: Client error. 5xx: Server error.
  // 
  // example:
  // 
  // 200
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The response message. If the request is successful, success is returned.
  // 
  // example:
  // 
  // successful
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The unique identifier of the request.
  // 
  // example:
  // 
  // E50FE4A6-C876-5D6F-8A09-93442308AA7B
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the request is successful.
  // 
  // example:
  // 
  // True
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s EnableReplicationResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableReplicationResponseBody) GoString() string {
  return s.String()
}

func (s *EnableReplicationResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EnableReplicationResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EnableReplicationResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableReplicationResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EnableReplicationResponseBody) SetCode(v string) *EnableReplicationResponseBody {
  s.Code = &v
  return s
}

func (s *EnableReplicationResponseBody) SetMessage(v string) *EnableReplicationResponseBody {
  s.Message = &v
  return s
}

func (s *EnableReplicationResponseBody) SetRequestId(v string) *EnableReplicationResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableReplicationResponseBody) SetSuccess(v bool) *EnableReplicationResponseBody {
  s.Success = &v
  return s
}

func (s *EnableReplicationResponseBody) Validate() error {
  return dara.Validate(s)
}

