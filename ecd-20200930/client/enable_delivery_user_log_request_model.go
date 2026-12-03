// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableDeliveryUserLogRequest interface {
  dara.Model
  String() string
  GoString() string
  SetRegionId(v string) *EnableDeliveryUserLogRequest
  GetRegionId() *string 
}

type EnableDeliveryUserLogRequest struct {
  // The region ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // cn-hangzhou
  RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s EnableDeliveryUserLogRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableDeliveryUserLogRequest) GoString() string {
  return s.String()
}

func (s *EnableDeliveryUserLogRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *EnableDeliveryUserLogRequest) SetRegionId(v string) *EnableDeliveryUserLogRequest {
  s.RegionId = &v
  return s
}

func (s *EnableDeliveryUserLogRequest) Validate() error {
  return dara.Validate(s)
}

