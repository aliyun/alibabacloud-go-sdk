// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSiteMonitorResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v *EnableSiteMonitorResponseBodyData) *EnableSiteMonitorResponseBody
  GetData() *EnableSiteMonitorResponseBodyData 
  SetRequestId(v string) *EnableSiteMonitorResponseBody
  GetRequestId() *string 
}

type EnableSiteMonitorResponseBody struct {
  // The result of the start operation, including the number of site monitoring tasks updated in this operation.
  Data *EnableSiteMonitorResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
  // Id of the request
  // 
  // example:
  // 
  // E429BD61-28F9-4BC7-9DCF-8E1970FEE2C4
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s EnableSiteMonitorResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableSiteMonitorResponseBody) GoString() string {
  return s.String()
}

func (s *EnableSiteMonitorResponseBody) GetData() *EnableSiteMonitorResponseBodyData  {
  return s.Data
}

func (s *EnableSiteMonitorResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableSiteMonitorResponseBody) SetData(v *EnableSiteMonitorResponseBodyData) *EnableSiteMonitorResponseBody {
  s.Data = v
  return s
}

func (s *EnableSiteMonitorResponseBody) SetRequestId(v string) *EnableSiteMonitorResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableSiteMonitorResponseBody) Validate() error {
  if s.Data != nil {
    if err := s.Data.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type EnableSiteMonitorResponseBodyData struct {
  // The number of site monitoring tasks updated to the running state in this start operation.
  // 
  // example:
  // 
  // 1
  Count *int32 `json:"count,omitempty" xml:"count,omitempty"`
}

func (s EnableSiteMonitorResponseBodyData) String() string {
  return dara.Prettify(s)
}

func (s EnableSiteMonitorResponseBodyData) GoString() string {
  return s.String()
}

func (s *EnableSiteMonitorResponseBodyData) GetCount() *int32  {
  return s.Count
}

func (s *EnableSiteMonitorResponseBodyData) SetCount(v int32) *EnableSiteMonitorResponseBodyData {
  s.Count = &v
  return s
}

func (s *EnableSiteMonitorResponseBodyData) Validate() error {
  return dara.Validate(s)
}

