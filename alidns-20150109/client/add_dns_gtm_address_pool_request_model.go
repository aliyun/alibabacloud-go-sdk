// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDnsGtmAddressPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddr(v []*AddDnsGtmAddressPoolRequestAddr) *AddDnsGtmAddressPoolRequest
	GetAddr() []*AddDnsGtmAddressPoolRequestAddr
	SetEvaluationCount(v int32) *AddDnsGtmAddressPoolRequest
	GetEvaluationCount() *int32
	SetInstanceId(v string) *AddDnsGtmAddressPoolRequest
	GetInstanceId() *string
	SetInterval(v int32) *AddDnsGtmAddressPoolRequest
	GetInterval() *int32
	SetIspCityNode(v []*AddDnsGtmAddressPoolRequestIspCityNode) *AddDnsGtmAddressPoolRequest
	GetIspCityNode() []*AddDnsGtmAddressPoolRequestIspCityNode
	SetLang(v string) *AddDnsGtmAddressPoolRequest
	GetLang() *string
	SetLbaStrategy(v string) *AddDnsGtmAddressPoolRequest
	GetLbaStrategy() *string
	SetMonitorExtendInfo(v string) *AddDnsGtmAddressPoolRequest
	GetMonitorExtendInfo() *string
	SetMonitorStatus(v string) *AddDnsGtmAddressPoolRequest
	GetMonitorStatus() *string
	SetName(v string) *AddDnsGtmAddressPoolRequest
	GetName() *string
	SetProtocolType(v string) *AddDnsGtmAddressPoolRequest
	GetProtocolType() *string
	SetTimeout(v int32) *AddDnsGtmAddressPoolRequest
	GetTimeout() *int32
	SetType(v string) *AddDnsGtmAddressPoolRequest
	GetType() *string
}

type AddDnsGtmAddressPoolRequest struct {
	// The list of addresses in the address pool.
	//
	// This parameter is required.
	Addr []*AddDnsGtmAddressPoolRequestAddr `json:"Addr,omitempty" xml:"Addr,omitempty" type:"Repeated"`
	// The number of consecutive health check failures.
	//
	// example:
	//
	// 2
	EvaluationCount *int32 `json:"EvaluationCount,omitempty" xml:"EvaluationCount,omitempty"`
	// The instance ID. <props="china">You can obtain the instance ID by calling the [DescribeDnsGtmInstances](https://www.alibabacloud.com/help/en/dns/api-alidns-2015-01-09-describednsgtminstances) operation.
	//
	// <props="intl">You can obtain the instance ID by calling the [DescribeDnsGtmInstances](https://www.alibabacloud.com/help/zh/dns/api-alidns-2015-01-09-describednsgtminstances?spm=a2c63.p38356.help-menu-search-29697.d_0) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// gtm-cn-cs02xyk****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The health check interval. Unit: seconds.
	//
	// example:
	//
	// 60
	Interval *int32 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The list of monitoring nodes in cities. When MonitorStatus is set to OPEN, at least one valid node must be configured in the node list.
	IspCityNode []*AddDnsGtmAddressPoolRequestIspCityNode `json:"IspCityNode,omitempty" xml:"IspCityNode,omitempty" type:"Repeated"`
	// The language of specific response parameters. Default value: en. Valid values: en, zh, and ja.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The load balancing policy. Valid values:
	//
	// - ALL_RR: returns all addresses.
	//
	// - RATIO: returns addresses based on weights.
	//
	// This parameter is required.
	//
	// example:
	//
	// ALL_RR
	LbaStrategy *string `json:"LbaStrategy,omitempty" xml:"LbaStrategy,omitempty"`
	// The extension information, which includes the parameters required for health checks of different protocols:
	//
	// - HTTP or HTTPS:
	//
	// 	- port: Health Check Port.
	//
	// 	- host: Host Settings.
	//
	// 	- path: the URL path.
	//
	// 	- code: the return code. A value greater than this return code is considered abnormal. Valid values: 400 and 500.
	//
	// 	- failureRate: the failed rate.
	//
	// 	- sni: specifies whether to enable Server Name Indication (SNI). This parameter is only used for the HTTPS protocol. Valid values:
	//
	// 	    - true: enables SNI.
	//
	// 	    - Other values: disables SNI.
	//
	// 	- nodeType: the type of the monitoring node used for health checks when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// - PING:
	//
	// 	- failureRate: the failed rate.
	//
	// 	- packetNum: the number of ping packets.
	//
	// 	- packetLossRate: the packet loss rate threshold.
	//
	// 	- nodeType: the type of the monitoring node used for health checks when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// - TCP:
	//
	// 	- port: Health Check Port.
	//
	// 	- failureRate: the failed rate.
	//
	// 	- nodeType: the type of the monitoring node used for health checks when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// example:
	//
	// {"failureRate":50,"port":80}
	MonitorExtendInfo *string `json:"MonitorExtendInfo,omitempty" xml:"MonitorExtendInfo,omitempty"`
	// The enabling status of health checks. Default value: CLOSE. If this parameter is set to OPEN, the health check configuration is verified. Otherwise, the configuration is discarded. Valid values:
	//
	// - OPEN: enabled.
	//
	// - CLOSE: shutdown.
	//
	// example:
	//
	// OPEN
	MonitorStatus *string `json:"MonitorStatus,omitempty" xml:"MonitorStatus,omitempty"`
	// The name of the address pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The protocol used for health checks. Valid values:
	//
	// - HTTP
	//
	// - HTTPS
	//
	// - PING
	//
	// - TCP
	//
	// example:
	//
	// TCP
	ProtocolType *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
	// The timeout period. Unit: milliseconds.
	//
	// example:
	//
	// 2000
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
	// The type of the address pool. Valid values:
	//
	// - IPV4: IPv4 address
	//
	// - IPV6: IPv6 address
	//
	// - DOMAIN: domain name
	//
	// This parameter is required.
	//
	// example:
	//
	// IPV4
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AddDnsGtmAddressPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s AddDnsGtmAddressPoolRequest) GoString() string {
	return s.String()
}

func (s *AddDnsGtmAddressPoolRequest) GetAddr() []*AddDnsGtmAddressPoolRequestAddr {
	return s.Addr
}

func (s *AddDnsGtmAddressPoolRequest) GetEvaluationCount() *int32 {
	return s.EvaluationCount
}

func (s *AddDnsGtmAddressPoolRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AddDnsGtmAddressPoolRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *AddDnsGtmAddressPoolRequest) GetIspCityNode() []*AddDnsGtmAddressPoolRequestIspCityNode {
	return s.IspCityNode
}

func (s *AddDnsGtmAddressPoolRequest) GetLang() *string {
	return s.Lang
}

func (s *AddDnsGtmAddressPoolRequest) GetLbaStrategy() *string {
	return s.LbaStrategy
}

func (s *AddDnsGtmAddressPoolRequest) GetMonitorExtendInfo() *string {
	return s.MonitorExtendInfo
}

func (s *AddDnsGtmAddressPoolRequest) GetMonitorStatus() *string {
	return s.MonitorStatus
}

func (s *AddDnsGtmAddressPoolRequest) GetName() *string {
	return s.Name
}

func (s *AddDnsGtmAddressPoolRequest) GetProtocolType() *string {
	return s.ProtocolType
}

func (s *AddDnsGtmAddressPoolRequest) GetTimeout() *int32 {
	return s.Timeout
}

func (s *AddDnsGtmAddressPoolRequest) GetType() *string {
	return s.Type
}

func (s *AddDnsGtmAddressPoolRequest) SetAddr(v []*AddDnsGtmAddressPoolRequestAddr) *AddDnsGtmAddressPoolRequest {
	s.Addr = v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetEvaluationCount(v int32) *AddDnsGtmAddressPoolRequest {
	s.EvaluationCount = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetInstanceId(v string) *AddDnsGtmAddressPoolRequest {
	s.InstanceId = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetInterval(v int32) *AddDnsGtmAddressPoolRequest {
	s.Interval = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetIspCityNode(v []*AddDnsGtmAddressPoolRequestIspCityNode) *AddDnsGtmAddressPoolRequest {
	s.IspCityNode = v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetLang(v string) *AddDnsGtmAddressPoolRequest {
	s.Lang = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetLbaStrategy(v string) *AddDnsGtmAddressPoolRequest {
	s.LbaStrategy = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetMonitorExtendInfo(v string) *AddDnsGtmAddressPoolRequest {
	s.MonitorExtendInfo = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetMonitorStatus(v string) *AddDnsGtmAddressPoolRequest {
	s.MonitorStatus = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetName(v string) *AddDnsGtmAddressPoolRequest {
	s.Name = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetProtocolType(v string) *AddDnsGtmAddressPoolRequest {
	s.ProtocolType = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetTimeout(v int32) *AddDnsGtmAddressPoolRequest {
	s.Timeout = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) SetType(v string) *AddDnsGtmAddressPoolRequest {
	s.Type = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequest) Validate() error {
	if s.Addr != nil {
		for _, item := range s.Addr {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.IspCityNode != nil {
		for _, item := range s.IspCityNode {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddDnsGtmAddressPoolRequestAddr struct {
	// The address.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223.5.XX.XX
	Addr *string `json:"Addr,omitempty" xml:"Addr,omitempty"`
	// The attribution information of the address, in JSON string format.
	//
	// - lineCode: the code of the line to which the address belongs.
	//
	// - lineCodeRectifyType: the rectification type of the line to which the address belongs. Default value: AUTO. Valid values:
	//
	//     - NO_NEED: no rectification.
	//
	//     - RECTIFIED: rectified.
	//
	//     - AUTO: automatic rectification.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"lineCodeRectifyType":"AUTO", "lineCode":[]}
	AttributeInfo *string `json:"AttributeInfo,omitempty" xml:"AttributeInfo,omitempty"`
	// The weight of the address.
	//
	// example:
	//
	// 1
	LbaWeight *int32 `json:"LbaWeight,omitempty" xml:"LbaWeight,omitempty"`
	// The mode of the address. Valid values:
	//
	// - SMART: intelligent return.
	//
	// - ONLINE: always online.
	//
	// - OFFLINE: always offline.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMART
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The description of the address.
	//
	// example:
	//
	// test
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s AddDnsGtmAddressPoolRequestAddr) String() string {
	return dara.Prettify(s)
}

func (s AddDnsGtmAddressPoolRequestAddr) GoString() string {
	return s.String()
}

func (s *AddDnsGtmAddressPoolRequestAddr) GetAddr() *string {
	return s.Addr
}

func (s *AddDnsGtmAddressPoolRequestAddr) GetAttributeInfo() *string {
	return s.AttributeInfo
}

func (s *AddDnsGtmAddressPoolRequestAddr) GetLbaWeight() *int32 {
	return s.LbaWeight
}

func (s *AddDnsGtmAddressPoolRequestAddr) GetMode() *string {
	return s.Mode
}

func (s *AddDnsGtmAddressPoolRequestAddr) GetRemark() *string {
	return s.Remark
}

func (s *AddDnsGtmAddressPoolRequestAddr) SetAddr(v string) *AddDnsGtmAddressPoolRequestAddr {
	s.Addr = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestAddr) SetAttributeInfo(v string) *AddDnsGtmAddressPoolRequestAddr {
	s.AttributeInfo = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestAddr) SetLbaWeight(v int32) *AddDnsGtmAddressPoolRequestAddr {
	s.LbaWeight = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestAddr) SetMode(v string) *AddDnsGtmAddressPoolRequestAddr {
	s.Mode = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestAddr) SetRemark(v string) *AddDnsGtmAddressPoolRequestAddr {
	s.Remark = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestAddr) Validate() error {
	return dara.Validate(s)
}

type AddDnsGtmAddressPoolRequestIspCityNode struct {
	// The code of the city. When MonitorStatus is set to OPEN, CityCode cannot be empty.
	//
	// For specific valid values, refer to the response data of the DescribeDnsGtmMonitorAvailableConfig operation.
	//
	// example:
	//
	// 503
	CityCode *string `json:"CityCode,omitempty" xml:"CityCode,omitempty"`
	// The code of the ISP. When MonitorStatus is set to OPEN, IspCode cannot be empty.
	//
	// For specific valid values, refer to the response data of the DescribeDnsGtmMonitorAvailableConfig operation.
	//
	// example:
	//
	// 465
	IspCode *string `json:"IspCode,omitempty" xml:"IspCode,omitempty"`
}

func (s AddDnsGtmAddressPoolRequestIspCityNode) String() string {
	return dara.Prettify(s)
}

func (s AddDnsGtmAddressPoolRequestIspCityNode) GoString() string {
	return s.String()
}

func (s *AddDnsGtmAddressPoolRequestIspCityNode) GetCityCode() *string {
	return s.CityCode
}

func (s *AddDnsGtmAddressPoolRequestIspCityNode) GetIspCode() *string {
	return s.IspCode
}

func (s *AddDnsGtmAddressPoolRequestIspCityNode) SetCityCode(v string) *AddDnsGtmAddressPoolRequestIspCityNode {
	s.CityCode = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestIspCityNode) SetIspCode(v string) *AddDnsGtmAddressPoolRequestIspCityNode {
	s.IspCode = &v
	return s
}

func (s *AddDnsGtmAddressPoolRequestIspCityNode) Validate() error {
	return dara.Validate(s)
}
