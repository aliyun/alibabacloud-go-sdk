// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayNetworkBandwidthResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetBuyURL(v string) *ExpandGatewayNetworkBandwidthResponseBody
  GetBuyURL() *string 
  SetCode(v string) *ExpandGatewayNetworkBandwidthResponseBody
  GetCode() *string 
  SetMessage(v string) *ExpandGatewayNetworkBandwidthResponseBody
  GetMessage() *string 
  SetRequestId(v string) *ExpandGatewayNetworkBandwidthResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *ExpandGatewayNetworkBandwidthResponseBody
  GetSuccess() *bool 
  SetTaskId(v string) *ExpandGatewayNetworkBandwidthResponseBody
  GetTaskId() *string 
}

type ExpandGatewayNetworkBandwidthResponseBody struct {
  // The payment URL for the subscription gateway.
  // 
  // example:
  // 
  // https://common-buy.aliyun.com/?commodityCode=hcs_sgw_csg_pre&orderType=UPGRADE&i
  BuyURL *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
  // The status code. A value of 200 indicates that the request is successful. Other values indicate that the request failed.
  // 
  // example:
  // 
  // 200
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The description of the request result.
  // 
  // example:
  // 
  // successful
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The ID of the request.
  // 
  // example:
  // 
  // 89398CFB-4EB6-4C7E-BB3C-EF213AC8****
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // The result of the request. Valid values:
  // 
  // - true: The request was successful.
  // 
  // - false: The request failed.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
  // The ID of the task.
  // 
  // example:
  // 
  // t-0001xv7je357xv4s****
  TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ExpandGatewayNetworkBandwidthResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayNetworkBandwidthResponseBody) GoString() string {
  return s.String()
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetBuyURL() *string  {
  return s.BuyURL
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetCode() *string  {
  return s.Code
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) GetTaskId() *string  {
  return s.TaskId
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetBuyURL(v string) *ExpandGatewayNetworkBandwidthResponseBody {
  s.BuyURL = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetCode(v string) *ExpandGatewayNetworkBandwidthResponseBody {
  s.Code = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetMessage(v string) *ExpandGatewayNetworkBandwidthResponseBody {
  s.Message = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetRequestId(v string) *ExpandGatewayNetworkBandwidthResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetSuccess(v bool) *ExpandGatewayNetworkBandwidthResponseBody {
  s.Success = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) SetTaskId(v string) *ExpandGatewayNetworkBandwidthResponseBody {
  s.TaskId = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponseBody) Validate() error {
  return dara.Validate(s)
}

