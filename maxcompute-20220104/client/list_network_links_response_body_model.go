// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNetworkLinksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListNetworkLinksResponseBodyData) *ListNetworkLinksResponseBody
	GetData() *ListNetworkLinksResponseBodyData
	SetErrorCode(v string) *ListNetworkLinksResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListNetworkLinksResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListNetworkLinksResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListNetworkLinksResponseBody
	GetRequestId() *string
}

type ListNetworkLinksResponseBody struct {
	// The returned data.
	Data *ListNetworkLinksResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The request ID.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListNetworkLinksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponseBody) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponseBody) GetData() *ListNetworkLinksResponseBodyData {
	return s.Data
}

func (s *ListNetworkLinksResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListNetworkLinksResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListNetworkLinksResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListNetworkLinksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNetworkLinksResponseBody) SetData(v *ListNetworkLinksResponseBodyData) *ListNetworkLinksResponseBody {
	s.Data = v
	return s
}

func (s *ListNetworkLinksResponseBody) SetErrorCode(v string) *ListNetworkLinksResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListNetworkLinksResponseBody) SetErrorMsg(v string) *ListNetworkLinksResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListNetworkLinksResponseBody) SetHttpCode(v int32) *ListNetworkLinksResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListNetworkLinksResponseBody) SetRequestId(v string) *ListNetworkLinksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNetworkLinksResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListNetworkLinksResponseBodyData struct {
	// The list of network link information.
	NetworkLinkInfoList []*ListNetworkLinksResponseBodyDataNetworkLinkInfoList `json:"networkLinkInfoList,omitempty" xml:"networkLinkInfoList,omitempty" type:"Repeated"`
}

func (s ListNetworkLinksResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponseBodyData) GetNetworkLinkInfoList() []*ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	return s.NetworkLinkInfoList
}

func (s *ListNetworkLinksResponseBodyData) SetNetworkLinkInfoList(v []*ListNetworkLinksResponseBodyDataNetworkLinkInfoList) *ListNetworkLinksResponseBodyData {
	s.NetworkLinkInfoList = v
	return s
}

func (s *ListNetworkLinksResponseBodyData) Validate() error {
	if s.NetworkLinkInfoList != nil {
		for _, item := range s.NetworkLinkInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListNetworkLinksResponseBodyDataNetworkLinkInfoList struct {
	// The creation time of the network connectivity. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1661914382000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the network link.
	//
	// example:
	//
	// analytics-vpc-link
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The network configuration of the pass-through network connectivity, including the vSwitch and security group. To retrieve this configuration, invoke GetNetworkLink.
	PassthroughProperties *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties `json:"passthroughProperties,omitempty" xml:"passthroughProperties,omitempty" type:"Struct"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The configuration of the reverse access network connectivity, including the destination address and active zone. To retrieve this configuration, invoke GetNetworkLink.
	ReverseaccessProperties *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties `json:"reverseaccessProperties,omitempty" xml:"reverseaccessProperties,omitempty" type:"Struct"`
	// The status.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The network type.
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

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetName() *string {
	return s.Name
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetPassthroughProperties() *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties {
	return s.PassthroughProperties
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetRegion() *string {
	return s.Region
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetReverseaccessProperties() *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties {
	return s.ReverseaccessProperties
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetStatus() *string {
	return s.Status
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetType() *string {
	return s.Type
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) GetVpcId() *string {
	return s.VpcId
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetCreateTime(v int64) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.CreateTime = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetName(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.Name = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetPassthroughProperties(v *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.PassthroughProperties = v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetRegion(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.Region = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetReverseaccessProperties(v *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.ReverseaccessProperties = v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetStatus(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.Status = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetType(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.Type = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) SetVpcId(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoList {
	s.VpcId = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoList) Validate() error {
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

type ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties struct {
	// The security group in the selected VPC.
	//
	// example:
	//
	// sg-2ze9v7m3p6k8x4t1s2ab
	SecurityGroup *string `json:"securityGroup,omitempty" xml:"securityGroup,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-2ze9v7m3p6k8x4t1s2ab
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
}

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) GetSecurityGroup() *string {
	return s.SecurityGroup
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) SetSecurityGroup(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties {
	s.SecurityGroup = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) SetVSwitchId(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties {
	s.VSwitchId = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListPassthroughProperties) Validate() error {
	return dara.Validate(s)
}

type ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties struct {
	// The destination IP address or domain name and port for reverse access. Multiple destinations are separated by semicolons.
	//
	// example:
	//
	// 192.0.2.10:443
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-beijing-a
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) GetTarget() *string {
	return s.Target
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) SetTarget(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties {
	s.Target = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) SetZoneId(v string) *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties {
	s.ZoneId = &v
	return s
}

func (s *ListNetworkLinksResponseBodyDataNetworkLinkInfoListReverseaccessProperties) Validate() error {
	return dara.Validate(s)
}
