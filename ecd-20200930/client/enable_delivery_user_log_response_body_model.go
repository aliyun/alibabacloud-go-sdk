// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableDeliveryUserLogResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableDeliveryUserLogResponseBody
  GetRequestId() *string 
}

type EnableDeliveryUserLogResponseBody struct {
  // The unique identifier of the API request.
  // 
  // example:
  // 
  // A87DBB05-653A-5E4B-B72B-5F4A1E07****
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s EnableDeliveryUserLogResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableDeliveryUserLogResponseBody) GoString() string {
  return s.String()
}

func (s *EnableDeliveryUserLogResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableDeliveryUserLogResponseBody) SetRequestId(v string) *EnableDeliveryUserLogResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableDeliveryUserLogResponseBody) Validate() error {
  return dara.Validate(s)
}

