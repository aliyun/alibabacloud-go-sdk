// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDnsGtmMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddrPoolId(v string) *AddDnsGtmMonitorRequest
	GetAddrPoolId() *string
	SetEvaluationCount(v int32) *AddDnsGtmMonitorRequest
	GetEvaluationCount() *int32
	SetInterval(v int32) *AddDnsGtmMonitorRequest
	GetInterval() *int32
	SetIspCityNode(v []*AddDnsGtmMonitorRequestIspCityNode) *AddDnsGtmMonitorRequest
	GetIspCityNode() []*AddDnsGtmMonitorRequestIspCityNode
	SetLang(v string) *AddDnsGtmMonitorRequest
	GetLang() *string
	SetMonitorExtendInfo(v string) *AddDnsGtmMonitorRequest
	GetMonitorExtendInfo() *string
	SetProtocolType(v string) *AddDnsGtmMonitorRequest
	GetProtocolType() *string
	SetTimeout(v int32) *AddDnsGtmMonitorRequest
	GetTimeout() *int32
}

type AddDnsGtmMonitorRequest struct {
	// The ID of the address pool. <props="china">You can obtain the ID by calling the [DescribeDnsGtmInstanceAddressPools](https://www.alibabacloud.com/help/en/dns/api-alidns-2015-01-09-describednsgtminstanceaddresspools) operation.
	//
	// <props="intl">You can obtain the ID by calling the [DescribeDnsGtmInstanceAddressPools](https://www.alibabacloud.com/help/zh/dns/api-alidns-2015-01-09-describednsgtminstanceaddresspools?spm=a2c63.p38356.help-menu-search-29697.d_0) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// po**
	AddrPoolId *string `json:"AddrPoolId,omitempty" xml:"AddrPoolId,omitempty"`
	// The number of consecutive health checks.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	EvaluationCount *int32 `json:"EvaluationCount,omitempty" xml:"EvaluationCount,omitempty"`
	// The health check interval. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	Interval *int32 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The list of monitoring city nodes.
	//
	// This parameter is required.
	IspCityNode []*AddDnsGtmMonitorRequestIspCityNode `json:"IspCityNode,omitempty" xml:"IspCityNode,omitempty" type:"Repeated"`
	// The language of specific response parameters. Default value: en. Valid values: en, zh, and ja.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The extension information, including the parameters required for health checks of different protocols:
	//
	// - HTTP(S):
	//
	// 	- port: the Health Check Port.
	//
	// 	- host: the host Settings.
	//
	// 	- path: the URL path.
	//
	// 	- code: If the return code is greater than a certain value, the health check is considered failed.
	//
	// 	- failureRate: the failure rate.
	//
	// 	- sni: specifies whether to enable Server Name Indication (SNI). This parameter is valid only when the protocol is HTTPS. Valid values:
	//
	// 	    - true: enabled.
	//
	// 	    - false: disabled.
	//
	// 	- nodeType: the type of the health check monitoring node when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// - PING:
	//
	// 	- failureRate: the failure rate.
	//
	// 	- packetNum: the number of ping packets.
	//
	// 	- packetLossRate: the ping packet loss rate.
	//
	// 	- nodeType: the type of the health check monitoring node when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// - TCP:
	//
	// 	- port: the Health Check Port.
	//
	// 	- failureRate: the failure rate.
	//
	// 	- nodeType: the type of the health check monitoring node when the IPAM pool type is DOMAIN. Valid values:
	//
	// 	    - IPV4
	//
	// 	    - IPV6
	//
	// > This field must be specified as a JSON character string.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"failureRate":50,"port":80}
	MonitorExtendInfo *string `json:"MonitorExtendInfo,omitempty" xml:"MonitorExtendInfo,omitempty"`
	// The protocol used for the health check. Valid values:
	//
	// - HTTP
	//
	// - HTTPS
	//
	// - PING
	//
	// - TCP
	//
	// This parameter is required.
	//
	// example:
	//
	// TCP
	ProtocolType *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
	// The timeout period. Unit: milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3000
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s AddDnsGtmMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s AddDnsGtmMonitorRequest) GoString() string {
	return s.String()
}

func (s *AddDnsGtmMonitorRequest) GetAddrPoolId() *string {
	return s.AddrPoolId
}

func (s *AddDnsGtmMonitorRequest) GetEvaluationCount() *int32 {
	return s.EvaluationCount
}

func (s *AddDnsGtmMonitorRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *AddDnsGtmMonitorRequest) GetIspCityNode() []*AddDnsGtmMonitorRequestIspCityNode {
	return s.IspCityNode
}

func (s *AddDnsGtmMonitorRequest) GetLang() *string {
	return s.Lang
}

func (s *AddDnsGtmMonitorRequest) GetMonitorExtendInfo() *string {
	return s.MonitorExtendInfo
}

func (s *AddDnsGtmMonitorRequest) GetProtocolType() *string {
	return s.ProtocolType
}

func (s *AddDnsGtmMonitorRequest) GetTimeout() *int32 {
	return s.Timeout
}

func (s *AddDnsGtmMonitorRequest) SetAddrPoolId(v string) *AddDnsGtmMonitorRequest {
	s.AddrPoolId = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetEvaluationCount(v int32) *AddDnsGtmMonitorRequest {
	s.EvaluationCount = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetInterval(v int32) *AddDnsGtmMonitorRequest {
	s.Interval = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetIspCityNode(v []*AddDnsGtmMonitorRequestIspCityNode) *AddDnsGtmMonitorRequest {
	s.IspCityNode = v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetLang(v string) *AddDnsGtmMonitorRequest {
	s.Lang = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetMonitorExtendInfo(v string) *AddDnsGtmMonitorRequest {
	s.MonitorExtendInfo = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetProtocolType(v string) *AddDnsGtmMonitorRequest {
	s.ProtocolType = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) SetTimeout(v int32) *AddDnsGtmMonitorRequest {
	s.Timeout = &v
	return s
}

func (s *AddDnsGtmMonitorRequest) Validate() error {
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

type AddDnsGtmMonitorRequestIspCityNode struct {
	// The city code of the monitoring node.
	//
	// example:
	//
	// 123
	CityCode *string `json:"CityCode,omitempty" xml:"CityCode,omitempty"`
	// The ISP code of the monitoring node.
	//
	// example:
	//
	// 123
	IspCode *string `json:"IspCode,omitempty" xml:"IspCode,omitempty"`
}

func (s AddDnsGtmMonitorRequestIspCityNode) String() string {
	return dara.Prettify(s)
}

func (s AddDnsGtmMonitorRequestIspCityNode) GoString() string {
	return s.String()
}

func (s *AddDnsGtmMonitorRequestIspCityNode) GetCityCode() *string {
	return s.CityCode
}

func (s *AddDnsGtmMonitorRequestIspCityNode) GetIspCode() *string {
	return s.IspCode
}

func (s *AddDnsGtmMonitorRequestIspCityNode) SetCityCode(v string) *AddDnsGtmMonitorRequestIspCityNode {
	s.CityCode = &v
	return s
}

func (s *AddDnsGtmMonitorRequestIspCityNode) SetIspCode(v string) *AddDnsGtmMonitorRequestIspCityNode {
	s.IspCode = &v
	return s
}

func (s *AddDnsGtmMonitorRequestIspCityNode) Validate() error {
	return dara.Validate(s)
}
