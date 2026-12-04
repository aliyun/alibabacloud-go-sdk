// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointByRegionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListEndpointByRegionResponseBodyData) *ListEndpointByRegionResponseBody
	GetData() *ListEndpointByRegionResponseBodyData
	SetErrorCode(v string) *ListEndpointByRegionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListEndpointByRegionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListEndpointByRegionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListEndpointByRegionResponseBody
	GetRequestId() *string
}

type ListEndpointByRegionResponseBody struct {
	// The MaxCompute service and Tunnel endpoints for various network types in the region.
	Data *ListEndpointByRegionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code returned when the request fails.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// EFAB5AA9-394A-5B28-81FB-A32F03C4DD13
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEndpointByRegionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponseBody) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponseBody) GetData() *ListEndpointByRegionResponseBodyData {
	return s.Data
}

func (s *ListEndpointByRegionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListEndpointByRegionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListEndpointByRegionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListEndpointByRegionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEndpointByRegionResponseBody) SetData(v *ListEndpointByRegionResponseBodyData) *ListEndpointByRegionResponseBody {
	s.Data = v
	return s
}

func (s *ListEndpointByRegionResponseBody) SetErrorCode(v string) *ListEndpointByRegionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListEndpointByRegionResponseBody) SetErrorMsg(v string) *ListEndpointByRegionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListEndpointByRegionResponseBody) SetHttpCode(v int32) *ListEndpointByRegionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListEndpointByRegionResponseBody) SetRequestId(v string) *ListEndpointByRegionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEndpointByRegionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListEndpointByRegionResponseBodyData struct {
	// The MaxCompute service and Tunnel endpoints for the Alibaba Cloud product interconnect network. The API retains the classic field name.
	Classic *ListEndpointByRegionResponseBodyDataClassic `json:"classic,omitempty" xml:"classic,omitempty" type:"Struct"`
	// The MaxCompute service and Tunnel endpoints for the Internet.
	External *ListEndpointByRegionResponseBodyDataExternal `json:"external,omitempty" xml:"external,omitempty" type:"Struct"`
	// The ID of the MaxCompute region to which these endpoints belong.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute service and Tunnel endpoints for Virtual Private Cloud (VPC).
	Vpc *ListEndpointByRegionResponseBodyDataVpc `json:"vpc,omitempty" xml:"vpc,omitempty" type:"Struct"`
}

func (s ListEndpointByRegionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponseBodyData) GetClassic() *ListEndpointByRegionResponseBodyDataClassic {
	return s.Classic
}

func (s *ListEndpointByRegionResponseBodyData) GetExternal() *ListEndpointByRegionResponseBodyDataExternal {
	return s.External
}

func (s *ListEndpointByRegionResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *ListEndpointByRegionResponseBodyData) GetVpc() *ListEndpointByRegionResponseBodyDataVpc {
	return s.Vpc
}

func (s *ListEndpointByRegionResponseBodyData) SetClassic(v *ListEndpointByRegionResponseBodyDataClassic) *ListEndpointByRegionResponseBodyData {
	s.Classic = v
	return s
}

func (s *ListEndpointByRegionResponseBodyData) SetExternal(v *ListEndpointByRegionResponseBodyDataExternal) *ListEndpointByRegionResponseBodyData {
	s.External = v
	return s
}

func (s *ListEndpointByRegionResponseBodyData) SetRegion(v string) *ListEndpointByRegionResponseBodyData {
	s.Region = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyData) SetVpc(v *ListEndpointByRegionResponseBodyDataVpc) *ListEndpointByRegionResponseBodyData {
	s.Vpc = v
	return s
}

func (s *ListEndpointByRegionResponseBodyData) Validate() error {
	if s.Classic != nil {
		if err := s.Classic.Validate(); err != nil {
			return err
		}
	}
	if s.External != nil {
		if err := s.External.Validate(); err != nil {
			return err
		}
	}
	if s.Vpc != nil {
		if err := s.Vpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListEndpointByRegionResponseBodyDataClassic struct {
	// The endpoint used to access the MaxCompute service over the Alibaba Cloud product interconnect network.
	//
	// example:
	//
	// https://service.cn-hangzhou-intranet.maxcompute.aliyun-inc.com/api
	McEndpoint *string `json:"mcEndpoint,omitempty" xml:"mcEndpoint,omitempty"`
	// The endpoint used for Tunnel data transfer over the Alibaba Cloud product interconnect network.
	//
	// example:
	//
	// https://dt.cn-hangzhou-intranet.maxcompute.aliyun-inc.com
	TunnelEndpoint *string `json:"tunnelEndpoint,omitempty" xml:"tunnelEndpoint,omitempty"`
}

func (s ListEndpointByRegionResponseBodyDataClassic) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponseBodyDataClassic) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponseBodyDataClassic) GetMcEndpoint() *string {
	return s.McEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataClassic) GetTunnelEndpoint() *string {
	return s.TunnelEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataClassic) SetMcEndpoint(v string) *ListEndpointByRegionResponseBodyDataClassic {
	s.McEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataClassic) SetTunnelEndpoint(v string) *ListEndpointByRegionResponseBodyDataClassic {
	s.TunnelEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataClassic) Validate() error {
	return dara.Validate(s)
}

type ListEndpointByRegionResponseBodyDataExternal struct {
	// The endpoint for public network access to the MaxCompute service.
	//
	// example:
	//
	// https://service.cn-hangzhou.maxcompute.aliyun.com/api
	McEndpoint *string `json:"mcEndpoint,omitempty" xml:"mcEndpoint,omitempty"`
	// The endpoint used for Tunnel data transfer over the Internet.
	//
	// example:
	//
	// https://dt.cn-hangzhou.maxcompute.aliyun.com
	TunnelEndpoint *string `json:"tunnelEndpoint,omitempty" xml:"tunnelEndpoint,omitempty"`
}

func (s ListEndpointByRegionResponseBodyDataExternal) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponseBodyDataExternal) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponseBodyDataExternal) GetMcEndpoint() *string {
	return s.McEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataExternal) GetTunnelEndpoint() *string {
	return s.TunnelEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataExternal) SetMcEndpoint(v string) *ListEndpointByRegionResponseBodyDataExternal {
	s.McEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataExternal) SetTunnelEndpoint(v string) *ListEndpointByRegionResponseBodyDataExternal {
	s.TunnelEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataExternal) Validate() error {
	return dara.Validate(s)
}

type ListEndpointByRegionResponseBodyDataVpc struct {
	// The endpoint used to access the MaxCompute service over a VPC.
	//
	// example:
	//
	// https://service.cn-hangzhou-vpc.maxcompute.aliyun-inc.com/api
	McEndpoint *string `json:"mcEndpoint,omitempty" xml:"mcEndpoint,omitempty"`
	// The endpoint used for Tunnel data transfer over a VPC.
	//
	// example:
	//
	// https://dt.cn-hangzhou-vpc.maxcompute.aliyun-inc.com
	TunnelEndpoint *string `json:"tunnelEndpoint,omitempty" xml:"tunnelEndpoint,omitempty"`
}

func (s ListEndpointByRegionResponseBodyDataVpc) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointByRegionResponseBodyDataVpc) GoString() string {
	return s.String()
}

func (s *ListEndpointByRegionResponseBodyDataVpc) GetMcEndpoint() *string {
	return s.McEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataVpc) GetTunnelEndpoint() *string {
	return s.TunnelEndpoint
}

func (s *ListEndpointByRegionResponseBodyDataVpc) SetMcEndpoint(v string) *ListEndpointByRegionResponseBodyDataVpc {
	s.McEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataVpc) SetTunnelEndpoint(v string) *ListEndpointByRegionResponseBodyDataVpc {
	s.TunnelEndpoint = &v
	return s
}

func (s *ListEndpointByRegionResponseBodyDataVpc) Validate() error {
	return dara.Validate(s)
}
