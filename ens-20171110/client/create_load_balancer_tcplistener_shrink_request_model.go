// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoadBalancerTCPListenerShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetBackendServerPort() *int32
	SetDescription(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetDescription() *string
	SetEipTransmit(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetEipTransmit() *string
	SetEstablishedTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetEstablishedTimeout() *int32
	SetHealthCheckConnectPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckConnectTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckConnectTimeout() *int32
	SetHealthCheckDomain(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckType(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckType() *string
	SetHealthCheckURI(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetHealthyThreshold() *int32
	SetListenerPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetLoadBalancerId() *string
	SetPersistenceTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetPersistenceTimeout() *int32
	SetScheduler(v string) *CreateLoadBalancerTCPListenerShrinkRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *CreateLoadBalancerTCPListenerShrinkRequest
	GetUnhealthyThreshold() *int32
}

type CreateLoadBalancerTCPListenerShrinkRequest struct {
	// The IDs of the access control policy groups to be associated. This parameter is required when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// Specifies whether to enable access control. `on`: enables access control. You must also specify `AclType` and `AclIds`. `off`: disables access control. This is the default value.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. `white`: whitelist. Only requests from sources that match the policy group entries are allowed. `black`: blacklist. Requests from sources that match the policy group entries are denied. This parameter is required when `AclStatus` is set to `on`.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The port used by the backend servers of the load balancing instance. Valid values: **1*	- to **65535**.
	//
	// example:
	//
	// 8080
	BackendServerPort *int32 `json:"BackendServerPort,omitempty" xml:"BackendServerPort,omitempty"`
	// The name of the listener. The name must be **1*	- to **80*	- characters in length.
	//
	// > It cannot start with `http://` or `https://`.
	//
	// example:
	//
	// example
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable EIP pass-through. Valid values:
	//
	// - **on**: enables EIP pass-through.
	//
	// - **off*	- (default): disables EIP pass-through.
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
	// The port used for health checks. Valid values: **1*	- to **65535**. If Settings for this parameter are not specified, the backend service port (BackendServerPort) is used.
	//
	// example:
	//
	// 8080
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The maximum timeout period for a health check response. If a backend ENS instance does not respond within the specified time, the health check fails.
	//
	// - Default value: 5.
	//
	// - Valid values: **1*	- to **300**.
	//
	// - Unit: seconds.
	//
	// > If the value of HealthCheckConnectTimeout is less than the value of HealthCheckInterval, HealthCheckConnectTimeout becomes invalid and the timeout period equals the value of HealthCheckInterval.
	//
	// example:
	//
	// 100
	HealthCheckConnectTimeout *int32 `json:"HealthCheckConnectTimeout,omitempty" xml:"HealthCheckConnectTimeout,omitempty"`
	// The domain name used for health checks.
	//
	// example:
	//
	// www.aliyundoc.com
	HealthCheckDomain *string `json:"HealthCheckDomain,omitempty" xml:"HealthCheckDomain,omitempty"`
	// The HTTP status codes that indicate a successful health check. Valid values:
	//
	// - **http_2xx*	- (default).
	//
	// - **http_3xx**.
	//
	// - **http_4xx**.
	//
	// - **http_5xx**.
	//
	// example:
	//
	// http_2xx
	HealthCheckHttpCode *string `json:"HealthCheckHttpCode,omitempty" xml:"HealthCheckHttpCode,omitempty"`
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Default value: **2**. Unit: seconds.
	//
	// example:
	//
	// 3
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The health check type. Valid values:
	//
	// - **tcp*	- (default).
	//
	// - **http**.
	//
	// example:
	//
	// tcp
	HealthCheckType *string `json:"HealthCheckType,omitempty" xml:"HealthCheckType,omitempty"`
	// The URI used for health checks. The URI must be **1*	- to **80*	- characters in length.
	//
	// > The URI must start with a forward slash (`/`) but cannot be only a forward slash (`/`).
	//
	// example:
	//
	// /checkpreload.htm
	HealthCheckURI *string `json:"HealthCheckURI,omitempty" xml:"HealthCheckURI,omitempty"`
	// The number of consecutive successful health checks required to change the health status of a backend server from fail (unreachable) to success (reachable). Valid values: **2*	- to **10**. Default value: **3**.
	//
	// example:
	//
	// 4
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The frontend port used by the load balancing instance to accept requests and forward them to backend servers. Valid values: **1*	- to **65535**.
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
	// lb-5ovkn1piwqmoqrfjdyhq4****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The timeout period for session persistence.
	//
	// - Default value: 0, which indicates that session persistence is disabled.
	//
	// - Valid values: **0*	- to **3600**.
	//
	// - Unit: seconds.
	//
	// example:
	//
	// 0
	PersistenceTimeout *int32 `json:"PersistenceTimeout,omitempty" xml:"PersistenceTimeout,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **wrr*	- (default): Backend servers with higher weights receive more requests.
	//
	// - **wlc**: Requests are distributed based on the weights and actual loads (number of connections) of backend servers. If the weights are the same, backend servers with fewer connections receive more requests.
	//
	// - **rr**: Requests are distributed to backend servers in sequence.
	//
	// - **sch**: Consistent hashing based on source IP addresses. Requests from the same source IP address are scheduled to the same backend server.
	//
	// - **tch**: Consistent hashing based on 4-tuples (source IP address + destination IP address + source port + destination port). Requests from the same flow are scheduled to the same backend server.
	//
	// example:
	//
	// wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The number of consecutive failed health checks required to change the health status of a backend server from success (reachable) to fail (unreachable). Valid values: **2*	- to **10**. Default value: **3**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s CreateLoadBalancerTCPListenerShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoadBalancerTCPListenerShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetEipTransmit() *string {
	return s.EipTransmit
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetEstablishedTimeout() *int32 {
	return s.EstablishedTimeout
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckConnectTimeout() *int32 {
	return s.HealthCheckConnectTimeout
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckType() *string {
	return s.HealthCheckType
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetPersistenceTimeout() *int32 {
	return s.PersistenceTimeout
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetAclIdsShrink(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetAclStatus(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetAclType(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.AclType = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetBackendServerPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.BackendServerPort = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetDescription(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetEipTransmit(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.EipTransmit = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetEstablishedTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.EstablishedTimeout = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckConnectPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckConnectTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckConnectTimeout = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckDomain(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckHttpCode(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckInterval(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckType(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckType = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthCheckURI(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetHealthyThreshold(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetListenerPort(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetLoadBalancerId(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetPersistenceTimeout(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.PersistenceTimeout = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetScheduler(v string) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) SetUnhealthyThreshold(v int32) *CreateLoadBalancerTCPListenerShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerTCPListenerShrinkRequest) Validate() error {
	return dara.Validate(s)
}
