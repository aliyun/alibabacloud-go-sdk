// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBuyURL(v string) *CreateGatewayResponseBody
	GetBuyURL() *string
	SetCode(v string) *CreateGatewayResponseBody
	GetCode() *string
	SetGatewayId(v string) *CreateGatewayResponseBody
	GetGatewayId() *string
	SetMessage(v string) *CreateGatewayResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewayResponseBody
	GetSuccess() *bool
}

type CreateGatewayResponseBody struct {
	// The purchase URL.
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
	// The ID of the gateway.
	//
	// example:
	//
	// gw-0001xv7je357zm9u6***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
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
}

func (s CreateGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewayResponseBody) GetBuyURL() *string {
	return s.BuyURL
}

func (s *CreateGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewayResponseBody) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewayResponseBody) SetBuyURL(v string) *CreateGatewayResponseBody {
	s.BuyURL = &v
	return s
}

func (s *CreateGatewayResponseBody) SetCode(v string) *CreateGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewayResponseBody) SetGatewayId(v string) *CreateGatewayResponseBody {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayResponseBody) SetMessage(v string) *CreateGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewayResponseBody) SetRequestId(v string) *CreateGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewayResponseBody) SetSuccess(v bool) *CreateGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewayResponseBody) Validate() error {
	return dara.Validate(s)
}
