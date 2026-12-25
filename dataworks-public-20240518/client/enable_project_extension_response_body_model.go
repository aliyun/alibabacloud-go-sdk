// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableProjectExtensionResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableProjectExtensionResponseBody
  GetRequestId() *string 
}

type EnableProjectExtensionResponseBody struct {
  // The request ID of the operation. This operation does not return the extension list. You can call ListEnabledExtensionsForProject to verify the result.
  // 
  // example:
  // 
  // 4BFA702A-9F6B-4ACF-81B5-0E6EF10EE823
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s EnableProjectExtensionResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableProjectExtensionResponseBody) GoString() string {
  return s.String()
}

func (s *EnableProjectExtensionResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableProjectExtensionResponseBody) SetRequestId(v string) *EnableProjectExtensionResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableProjectExtensionResponseBody) Validate() error {
  return dara.Validate(s)
}

