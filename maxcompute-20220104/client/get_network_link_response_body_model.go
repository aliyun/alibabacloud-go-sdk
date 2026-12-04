// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNetworkLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetNetworkLinkResponseBodyData) *GetNetworkLinkResponseBody
	GetData() *GetNetworkLinkResponseBodyData
	SetErrorCode(v string) *GetNetworkLinkResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetNetworkLinkResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetNetworkLinkResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetNetworkLinkResponseBody
	GetRequestId() *string
}

type GetNetworkLinkResponseBody struct {
	// The business data of the network connectivity.
	Data *GetNetworkLinkResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetNetworkLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkResponseBody) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkResponseBody) GetData() *GetNetworkLinkResponseBodyData {
	return s.Data
}

func (s *GetNetworkLinkResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetNetworkLinkResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetNetworkLinkResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetNetworkLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetNetworkLinkResponseBody) SetData(v *GetNetworkLinkResponseBodyData) *GetNetworkLinkResponseBody {
	s.Data = v
	return s
}

func (s *GetNetworkLinkResponseBody) SetErrorCode(v string) *GetNetworkLinkResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetNetworkLinkResponseBody) SetErrorMsg(v string) *GetNetworkLinkResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetNetworkLinkResponseBody) SetHttpCode(v int32) *GetNetworkLinkResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetNetworkLinkResponseBody) SetRequestId(v string) *GetNetworkLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetNetworkLinkResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetNetworkLinkResponseBodyData struct {
	// The creation time of the network connectivity. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1661914382000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the network connectivity.
	//
	// example:
	//
	// analytics-vpc-link
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configurations of the passthrough network connectivity, including the vSwitch and security group.
	PassthroughProperties *GetNetworkLinkResponseBodyDataPassthroughProperties `json:"passthroughProperties,omitempty" xml:"passthroughProperties,omitempty" type:"Struct"`
	// The region ID of the network connectivity.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The configurations of the reverse access network connectivity, including the destination address and active zone.
	ReverseaccessProperties *GetNetworkLinkResponseBodyDataReverseaccessProperties `json:"reverseaccessProperties,omitempty" xml:"reverseaccessProperties,omitempty" type:"Struct"`
	// The current status of the network connectivity.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the network connectivity, such as PASSTHROUGH or reverse access (REVERSEACCESS).
	//
	// example:
	//
	// PASSTHROUGH
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The ID of the VPC associated with the network connectivity.
	//
	// example:
	//
	// vpc-2ze9v7m3p6k8x4t1s2ab
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetNetworkLinkResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetNetworkLinkResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetNetworkLinkResponseBodyData) GetPassthroughProperties() *GetNetworkLinkResponseBodyDataPassthroughProperties {
	return s.PassthroughProperties
}

func (s *GetNetworkLinkResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *GetNetworkLinkResponseBodyData) GetReverseaccessProperties() *GetNetworkLinkResponseBodyDataReverseaccessProperties {
	return s.ReverseaccessProperties
}

func (s *GetNetworkLinkResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetNetworkLinkResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetNetworkLinkResponseBodyData) GetVpcId() *string {
	return s.VpcId
}

func (s *GetNetworkLinkResponseBodyData) SetCreateTime(v int64) *GetNetworkLinkResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetName(v string) *GetNetworkLinkResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetPassthroughProperties(v *GetNetworkLinkResponseBodyDataPassthroughProperties) *GetNetworkLinkResponseBodyData {
	s.PassthroughProperties = v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetRegion(v string) *GetNetworkLinkResponseBodyData {
	s.Region = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetReverseaccessProperties(v *GetNetworkLinkResponseBodyDataReverseaccessProperties) *GetNetworkLinkResponseBodyData {
	s.ReverseaccessProperties = v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetStatus(v string) *GetNetworkLinkResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetType(v string) *GetNetworkLinkResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) SetVpcId(v string) *GetNetworkLinkResponseBodyData {
	s.VpcId = &v
	return s
}

func (s *GetNetworkLinkResponseBodyData) Validate() error {
	if s.PassthroughProperties != nil {
		if err := s.PassthroughProperties.Validate(); err != nil {
			return err
		}
	}
	if s.ReverseaccessProperties != nil {
		if err := s.ReverseaccessProperties.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetNetworkLinkResponseBodyDataPassthroughProperties struct {
	// The ID of the security group used by the passthrough connection.
	//
	// example:
	//
	// sg-2ze9v7m3p6k8x4t1s2ab
	SecurityGroup *string `json:"securityGroup,omitempty" xml:"securityGroup,omitempty"`
	// The ID of the vSwitch used by the passthrough connection.
	//
	// example:
	//
	// vsw-2ze9v7m3p6k8x4t1s2ab
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
}

func (s GetNetworkLinkResponseBodyDataPassthroughProperties) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkResponseBodyDataPassthroughProperties) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkResponseBodyDataPassthroughProperties) GetSecurityGroup() *string {
	return s.SecurityGroup
}

func (s *GetNetworkLinkResponseBodyDataPassthroughProperties) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *GetNetworkLinkResponseBodyDataPassthroughProperties) SetSecurityGroup(v string) *GetNetworkLinkResponseBodyDataPassthroughProperties {
	s.SecurityGroup = &v
	return s
}

func (s *GetNetworkLinkResponseBodyDataPassthroughProperties) SetVSwitchId(v string) *GetNetworkLinkResponseBodyDataPassthroughProperties {
	s.VSwitchId = &v
	return s
}

func (s *GetNetworkLinkResponseBodyDataPassthroughProperties) Validate() error {
	return dara.Validate(s)
}

type GetNetworkLinkResponseBodyDataReverseaccessProperties struct {
	// The destination IP address or domain name and port for reverse access. Multiple destinations are separated by semicolons.
	//
	// example:
	//
	// 192.0.2.10:443
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
	// The active zone ID of the reverse access network connectivity.
	//
	// example:
	//
	// cn-beijing-a
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s GetNetworkLinkResponseBodyDataReverseaccessProperties) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkResponseBodyDataReverseaccessProperties) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkResponseBodyDataReverseaccessProperties) GetTarget() *string {
	return s.Target
}

func (s *GetNetworkLinkResponseBodyDataReverseaccessProperties) GetZoneId() *string {
	return s.ZoneId
}

func (s *GetNetworkLinkResponseBodyDataReverseaccessProperties) SetTarget(v string) *GetNetworkLinkResponseBodyDataReverseaccessProperties {
	s.Target = &v
	return s
}

func (s *GetNetworkLinkResponseBodyDataReverseaccessProperties) SetZoneId(v string) *GetNetworkLinkResponseBodyDataReverseaccessProperties {
	s.ZoneId = &v
	return s
}

func (s *GetNetworkLinkResponseBodyDataReverseaccessProperties) Validate() error {
	return dara.Validate(s)
}
