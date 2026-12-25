// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoadBalancerUDPListenerAttributeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetBackendServerPort() *int32
	SetDescription(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetDescription() *string
	SetEipTransmit(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetEipTransmit() *string
	SetEstablishedTimeout(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetEstablishedTimeout() *int32
	SetHealthCheckConnectPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckConnectTimeout(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthCheckConnectTimeout() *int32
	SetHealthCheckExp(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthCheckExp() *string
	SetHealthCheckInterval(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckReq(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthCheckReq() *string
	SetHealthyThreshold(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetHealthyThreshold() *int32
	SetListenerPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetLoadBalancerId() *string
	SetScheduler(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest
	GetUnhealthyThreshold() *int32
}

type SetLoadBalancerUDPListenerAttributeShrinkRequest struct {
	// The list of access control policy group IDs to associate. Specify this parameter only when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs. The specified list completely replaces the original associations instead of appending to them.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// The access control status. Valid values: `on`: Enables or updates access control. You must also specify `AclType` and `AclIds`. `off`: Disables access control and disassociates all policy groups. Do not specify `AclType` or `AclIds`. If none of the three parameters are specified, the original access control configuration remains unchanged.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. Valid values: `white`: Whitelist. Only access from sources that match the policy group entries is allowed. `black`: Blacklist. Access from sources that match the policy group entries is denied. Specify this parameter only when `AclStatus` is set to `on`. This parameter is required when `AclStatus` is set to `on`.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The port used by the backend server of the load balancing instance. Valid values: 1 to 65535.
	//
	// example:
	//
	// 8080
	BackendServerPort *int32 `json:"BackendServerPort,omitempty" xml:"BackendServerPort,omitempty"`
	// The name of the listener. The name must be **1*	- to **80*	- characters in length.
	//
	// > The name cannot start with `http://` or `https://`.
	//
	// example:
	//
	// example
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable EIP pass-through. Valid values:
	//
	// - **on**: Enables EIP pass-through.
	//
	// - **off**: Disables EIP pass-through. This is the default value.
	//
	// example:
	//
	// on
	EipTransmit *string `json:"EipTransmit,omitempty" xml:"EipTransmit,omitempty"`
	// The connection timeout period. Valid values: **10*	- to **900**. Default value: **900**. Unit: seconds.
	//
	// example:
	//
	// 500
	EstablishedTimeout *int32 `json:"EstablishedTimeout,omitempty" xml:"EstablishedTimeout,omitempty"`
	// The port used for health checks. Valid values: **1*	- to **65535**. If you do not specify this parameter in the Settings, the backend service port (BackendServerPort) is used.
	//
	// example:
	//
	// 8080
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The timeout period for a health check response. If a backend ENS instance does not respond within the specified timeout period, the health check fails.
	//
	// - Default value: 5.
	//
	// - Valid values: **1*	- to **300**.
	//
	// - Unit: seconds.
	//
	// > If the value of HealthCheckConnectTimeout is less than the value of HealthCheckInterval, HealthCheckConnectTimeout is ignored and the value of HealthCheckInterval is used as the timeout period.
	//
	// example:
	//
	// 100
	HealthCheckConnectTimeout *int32 `json:"HealthCheckConnectTimeout,omitempty" xml:"HealthCheckConnectTimeout,omitempty"`
	// The response string for UDP health checks. The string can contain only letters and digits and can be up to 64 characters in length.
	//
	// example:
	//
	// ok
	HealthCheckExp *string `json:"HealthCheckExp,omitempty" xml:"HealthCheckExp,omitempty"`
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Unit: seconds.
	//
	// example:
	//
	// 5
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The request string for UDP health checks. The string can contain only letters and digits and can be up to 64 characters in length.
	//
	// example:
	//
	// hello
	HealthCheckReq *string `json:"HealthCheckReq,omitempty" xml:"HealthCheckReq,omitempty"`
	// The number of consecutive successful health checks that must occur before a backend server is declared healthy (from fail to success). Valid values: **2*	- to **10**.
	//
	// example:
	//
	// 4
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The frontend port of the listener whose attributes you want to modify. Valid values: **1*	- to **65535**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 80
	ListenerPort *int32 `json:"ListenerPort,omitempty" xml:"ListenerPort,omitempty"`
	// The ID of the load balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lb-5pzipr2fszqtl2xf64uy5****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **wrr**: Backend servers with higher weights receive more requests.
	//
	// - **wlc**: Requests are distributed based on the weights and actual loads (connections) of backend servers. If two backend servers have the same weight, the backend server with fewer connections receives more requests.
	//
	// - **rr**: Requests are evenly and sequentially distributed to backend servers.
	//
	// - **sch**: Consistent hashing based on source IP addresses. Requests from the same source IP address are distributed to the same backend server.
	//
	// - **tch**: Consistent hashing based on quadruples (source IP address, destination IP address, source port, and destination port). Requests from the same stream are distributed to the same backend server.
	//
	// - **qch**: Consistent hashing based on QUIC Connection IDs. Requests with the same QUIC Connection ID are distributed to the same backend server.
	//
	// - **iqch**: Consistent hashing based on specific three bytes of the iQUIC CID. Requests with the same 2nd to 4th bytes are distributed to the same backend server.
	//
	// example:
	//
	// wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The number of consecutive failed health checks that must occur before a backend server is declared unhealthy (from success to fail). Valid values: **2*	- to **10**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s SetLoadBalancerUDPListenerAttributeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLoadBalancerUDPListenerAttributeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetEipTransmit() *string {
	return s.EipTransmit
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetEstablishedTimeout() *int32 {
	return s.EstablishedTimeout
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthCheckConnectTimeout() *int32 {
	return s.HealthCheckConnectTimeout
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthCheckExp() *string {
	return s.HealthCheckExp
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthCheckReq() *string {
	return s.HealthCheckReq
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetAclIdsShrink(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetAclStatus(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetAclType(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.AclType = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetBackendServerPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.BackendServerPort = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetDescription(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.Description = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetEipTransmit(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.EipTransmit = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetEstablishedTimeout(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.EstablishedTimeout = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthCheckConnectPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthCheckConnectTimeout(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthCheckConnectTimeout = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthCheckExp(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthCheckExp = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthCheckInterval(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthCheckReq(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthCheckReq = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetHealthyThreshold(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetListenerPort(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetLoadBalancerId(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetScheduler(v string) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) SetUnhealthyThreshold(v int32) *SetLoadBalancerUDPListenerAttributeShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerUDPListenerAttributeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
