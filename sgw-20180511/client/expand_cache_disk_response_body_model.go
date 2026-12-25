// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandCacheDiskResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetBuyURL(v string) *ExpandCacheDiskResponseBody
  GetBuyURL() *string 
  SetCode(v string) *ExpandCacheDiskResponseBody
  GetCode() *string 
  SetMessage(v string) *ExpandCacheDiskResponseBody
  GetMessage() *string 
  SetRequestId(v string) *ExpandCacheDiskResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExpandCacheDiskResponseBody
  GetSuccess() *bool 
  SetTaskId(v string) *ExpandCacheDiskResponseBody
  GetTaskId() *string 
}

type ExpandCacheDiskResponseBody struct {
  // The URL that is used to pay for the subscription cache disk.
  // 
  // example:
  // 
  // https://common-buy.aliyun.com/?commodityCode=hcs_sgw_csg_pre&request={"gateway_id":"gw-0007va9bnidei3s8a***”,”directBuy":"false","gateway_class":"standard","cache_cloud_efficiency_size":0}&regionId=cn-hangzhou#/buy
  BuyURL *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
  // The status code. A status code of 200 indicates that the request was successful.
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
  // The ID of the request.
  // 
  // example:
  // 
  // F8B59F29-453D-49BF-8673-EEB8F9F2D5C6
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the request was successful. Valid values:
  // 
  // - true: Yes.
  // 
  // - false: No.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
  // The ID of the task.
  // 
  // example:
  // 
  // t-000eg44nmxbsh3qk3***
  TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ExpandCacheDiskResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExpandCacheDiskResponseBody) GoString() string {
  return s.String()
}

func (s *ExpandCacheDiskResponseBody) GetBuyURL() *string  {
  return s.BuyURL
}

func (s *ExpandCacheDiskResponseBody) GetCode() *string  {
  return s.Code
}

func (s *ExpandCacheDiskResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *ExpandCacheDiskResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExpandCacheDiskResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExpandCacheDiskResponseBody) GetTaskId() *string  {
  return s.TaskId
}

func (s *ExpandCacheDiskResponseBody) SetBuyURL(v string) *ExpandCacheDiskResponseBody {
  s.BuyURL = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) SetCode(v string) *ExpandCacheDiskResponseBody {
  s.Code = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) SetMessage(v string) *ExpandCacheDiskResponseBody {
  s.Message = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) SetRequestId(v string) *ExpandCacheDiskResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) SetSuccess(v bool) *ExpandCacheDiskResponseBody {
  s.Success = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) SetTaskId(v string) *ExpandCacheDiskResponseBody {
  s.TaskId = &v
  return s
}

func (s *ExpandCacheDiskResponseBody) Validate() error {
  return dara.Validate(s)
}

