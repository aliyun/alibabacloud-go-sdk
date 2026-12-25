// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoadBalancerTCPListenerAttributeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetBackendServerPort() *int32
	SetDescription(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetDescription() *string
	SetEipTransmit(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetEipTransmit() *string
	SetEstablishedTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetEstablishedTimeout() *int32
	SetHealthCheckConnectPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckConnectTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckConnectTimeout() *int32
	SetHealthCheckDomain(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckType(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckType() *string
	SetHealthCheckURI(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetHealthyThreshold() *int32
	SetListenerPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetLoadBalancerId() *string
	SetPersistenceTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetPersistenceTimeout() *int32
	SetScheduler(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest
	GetUnhealthyThreshold() *int32
}

type SetLoadBalancerTCPListenerAttributeShrinkRequest struct {
	// The complete list of access control policy group IDs to associate. Specify this parameter only when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs. This list replaces the original associations entirely instead of appending to them.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// The access control switch. Valid values:
	//
	// - `on`: enables or updates access control. You must also specify `AclType` and `AclIds`.
	//
	// - `off`: disables access control and dissociates all policy groups. Do not specify `AclType` or `AclIds`.
	//
	// If none of the three parameters are specified, the original access control configuration remains unchanged.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. Valid values:
	//
	// - `white`: whitelist. Only access from sources that match the policy group entries is allowed.
	//
	// - `black`: blacklist. Access from sources that match the policy group entries is denied.
	//
	// Specify this parameter only when `AclStatus` is set to `on`. This parameter is required when `AclStatus` is set to `on`.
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
	// The description of the listener. The description must be **1*	- to **80*	- characters in length.
	//
	// > The description cannot start with `http://` or `https://`.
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
	// The connection timeout period. Valid values: **10*	- to **900**. Unit: seconds.
	//
	// example:
	//
	// 500
	EstablishedTimeout *int32 `json:"EstablishedTimeout,omitempty" xml:"EstablishedTimeout,omitempty"`
	// The port used for health checks. Valid values: **1*	- to **65535**. If you do not configure the Settings for this parameter, the backend service port (BackendServerPort) is used.
	//
	// example:
	//
	// 8000
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The maximum timeout period for a health check response. If a backend ENS instance does not respond within the specified period, the health check fails.
	//
	// - Default value: 5.
	//
	// - Valid values: **1*	- to **300**.
	//
	// - Unit: seconds.
	//
	// > If the value of HealthCheckConnectTimeout is less than the value of HealthCheckInterval, HealthCheckConnectTimeout is ignored and the timeout period is the value of HealthCheckInterval.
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
	// - **http_2xx*	- (default)
	//
	// - **http_3xx**
	//
	// - **http_4xx**
	//
	// - **http_5xx**
	//
	// example:
	//
	// http_2xx
	HealthCheckHttpCode *string `json:"HealthCheckHttpCode,omitempty" xml:"HealthCheckHttpCode,omitempty"`
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Unit: seconds.
	//
	// example:
	//
	// 5
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The health check type. Valid values:
	//
	// - **tcp*	- (default)
	//
	// - **http**
	//
	// example:
	//
	// tcp
	HealthCheckType *string `json:"HealthCheckType,omitempty" xml:"HealthCheckType,omitempty"`
	// The URI used for health checks. The URI must be **1*	- to **80*	- characters in length.
	//
	// > The URI cannot be only `/`, but must start with `/`.
	//
	// example:
	//
	// /aliyundoc/index.html
	HealthCheckURI *string `json:"HealthCheckURI,omitempty" xml:"HealthCheckURI,omitempty"`
	// The number of consecutive successful health checks that must occur before the health check status of a backend server changes from fail (unreachable) to success (reachable). Valid values: **2*	- to **10**.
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
	// lb-5snthcyu1x10g7tywj7iu****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The timeout period for session persistence.
	//
	// - Default value: 0. This value indicates that session persistence is disabled.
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
	// - **wrr**: Backend servers with higher weights receive more requests.
	//
	// - **wlc**: Requests are distributed based on the weights and actual loads (number of connections) of backend servers. If two backend servers have the same weight, the backend server with fewer connections receives more requests.
	//
	// - **rr**: Requests are evenly and sequentially distributed to backend servers.
	//
	// - **sch**: Consistent hashing based on source IP addresses. Requests from the same source IP address are distributed to the same backend server.
	//
	// - **tch**: Consistent hashing based on four tuples (source IP address, destination IP address, source port, and destination port). Requests from the same stream are distributed to the same backend server.
	//
	// example:
	//
	// wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The number of consecutive failed health checks that must occur before the health check status of a backend server changes from success (reachable) to fail (unreachable). Valid values: **2*	- to **10**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s SetLoadBalancerTCPListenerAttributeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLoadBalancerTCPListenerAttributeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetEipTransmit() *string {
	return s.EipTransmit
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetEstablishedTimeout() *int32 {
	return s.EstablishedTimeout
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckConnectTimeout() *int32 {
	return s.HealthCheckConnectTimeout
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckType() *string {
	return s.HealthCheckType
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetPersistenceTimeout() *int32 {
	return s.PersistenceTimeout
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetAclIdsShrink(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetAclStatus(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetAclType(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.AclType = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetBackendServerPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.BackendServerPort = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetDescription(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.Description = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetEipTransmit(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.EipTransmit = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetEstablishedTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.EstablishedTimeout = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckConnectPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckConnectTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckConnectTimeout = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckDomain(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckHttpCode(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckInterval(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckType(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckType = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthCheckURI(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetHealthyThreshold(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetListenerPort(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetLoadBalancerId(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetPersistenceTimeout(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.PersistenceTimeout = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetScheduler(v string) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) SetUnhealthyThreshold(v int32) *SetLoadBalancerTCPListenerAttributeShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerTCPListenerAttributeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
