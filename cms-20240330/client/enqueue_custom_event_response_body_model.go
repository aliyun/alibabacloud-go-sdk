// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnqueueCustomEventResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v string) *EnqueueCustomEventResponseBody
  GetData() *string 
  SetRequestId(v string) *EnqueueCustomEventResponseBody
  GetRequestId() *string 
}

type EnqueueCustomEventResponseBody struct {
  // The IDs of the events reported in this request in normal mode. If multiple events are reported at a time, the IDs are separated by commas.
  // 
  // example:
  // 
  // e3da2c139b02463a9d60b5545b1ca1f5
  Data *string `json:"data,omitempty" xml:"data,omitempty"`
  // Id of the request
  // 
  // example:
  // 
  // cms_c7a819b420c648bda8e1f5d02634c987
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s EnqueueCustomEventResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnqueueCustomEventResponseBody) GoString() string {
  return s.String()
}

func (s *EnqueueCustomEventResponseBody) GetData() *string  {
  return s.Data
}

func (s *EnqueueCustomEventResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnqueueCustomEventResponseBody) SetData(v string) *EnqueueCustomEventResponseBody {
  s.Data = &v
  return s
}

func (s *EnqueueCustomEventResponseBody) SetRequestId(v string) *EnqueueCustomEventResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnqueueCustomEventResponseBody) Validate() error {
  return dara.Validate(s)
}

