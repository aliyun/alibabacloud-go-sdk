// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayCacheDiskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBuyURL(v string) *CreateGatewayCacheDiskResponseBody
	GetBuyURL() *string
	SetCode(v string) *CreateGatewayCacheDiskResponseBody
	GetCode() *string
	SetMessage(v string) *CreateGatewayCacheDiskResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewayCacheDiskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayCacheDiskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateGatewayCacheDiskResponseBody
	GetTaskId() *string
}

type CreateGatewayCacheDiskResponseBody struct {
	// The purchase URL for subscription gateways.
	//
	// example:
	//
	// https://common-buy.aliyun.com/?commodityCode=hcs_sgw_csg_pre&request={"gateway_id":"gw-0007va9bnidei3s8a***","directBuy":"false","gateway_class":"standard","cache_cloud_efficiency_size":0}&regionId=cn-hangzhou#/buy
	BuyURL *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
	// The HTTP status code. A status code of 200 indicates that the request is successful.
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
	// 8E69E1A1-9076-4C8C-8ADF-ACD253886E22
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task that creates the cache disk for pay-as-you-go gateways.
	//
	// example:
	//
	// t-0001xv7je357xv4st***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateGatewayCacheDiskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayCacheDiskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayCacheDiskResponseBody) GetBuyURL() *string {
	return s.BuyURL
}

func (s *CreateGatewayCacheDiskResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayCacheDiskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewayCacheDiskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayCacheDiskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayCacheDiskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateGatewayCacheDiskResponseBody) SetBuyURL(v string) *CreateGatewayCacheDiskResponseBody {
	s.BuyURL = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) SetCode(v string) *CreateGatewayCacheDiskResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) SetMessage(v string) *CreateGatewayCacheDiskResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) SetRequestId(v string) *CreateGatewayCacheDiskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) SetSuccess(v bool) *CreateGatewayCacheDiskResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) SetTaskId(v string) *CreateGatewayCacheDiskResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateGatewayCacheDiskResponseBody) Validate() error {
	return dara.Validate(s)
}
