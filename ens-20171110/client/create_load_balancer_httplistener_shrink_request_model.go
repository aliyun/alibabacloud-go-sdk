// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoadBalancerHTTPListenerShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetBackendServerPort() *int32
	SetDescription(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetDescription() *string
	SetForwardPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetForwardPort() *int32
	SetHealthCheck(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheck() *string
	SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckMethod() *string
	SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckTimeout() *int32
	SetHealthCheckURI(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetHealthyThreshold() *int32
	SetIdleTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetIdleTimeout() *int32
	SetListenerForward(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetListenerForward() *string
	SetListenerPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetLoadBalancerId() *string
	SetRequestTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetRequestTimeout() *int32
	SetScheduler(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetUnhealthyThreshold() *int32
	SetXForwardedFor(v string) *CreateLoadBalancerHTTPListenerShrinkRequest
	GetXForwardedFor() *string
}

type CreateLoadBalancerHTTPListenerShrinkRequest struct {
	// The list of access control policy group IDs to be associated. This parameter is required when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// Specifies whether to enable access control. `on`: enables access control. You must also specify `AclType` and `AclIds`. `off` (default): disables access control.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. `white`: whitelist. Only requests from sources that match the entries in the specified ACLs are allowed. `black`: blacklist. Requests from sources that match the entries in the specified ACLs are denied. This parameter is required when `AclStatus` is set to `on`.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The port used by the backend server of the load balancing instance. Valid values: **1*	- to **65535**.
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
	// Listener description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The forwarding port for HTTP-to-HTTPS listeners.
	//
	// example:
	//
	// 0
	ForwardPort *int32 `json:"ForwardPort,omitempty" xml:"ForwardPort,omitempty"`
	// Specifies whether to enable health checks. Valid values:
	//
	// - **on**: enables health checks.
	//
	// - **off**: disables health checks.
	//
	// This parameter is required.
	//
	// example:
	//
	// on
	HealthCheck *string `json:"HealthCheck,omitempty" xml:"HealthCheck,omitempty"`
	// The port of the backend server used for health checks. Valid values: **1*	- to **65535**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 30040
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The domain name used for health checks.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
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
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// http_2xx
	HealthCheckHttpCode *string `json:"HealthCheckHttpCode,omitempty" xml:"HealthCheckHttpCode,omitempty"`
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Default value: **2**. Unit: seconds.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 2
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The health check method for HTTP listeners. Valid values:
	//
	// - **head*	- (default).
	//
	// - **get**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// head
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The timeout period for a health check response. If a backend ENS instance does not respond within the specified timeout period, the health check fails.
	//
	// - Default value: 5.
	//
	// - Valid values: **1*	- to **300**.
	//
	// - Unit: seconds.
	//
	// > - This parameter takes effect only when HealthCheck is set to on.
	//
	// > - If the value of HealthCheckTimeout is less than the value of HealthCheckInterval, HealthCheckTimeout is invalid and the timeout period is the value of HealthCheckInterval.
	//
	// example:
	//
	// 5
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The URI used for health checks. The URI must be **1*	- to **80*	- characters in length.
	//
	// > - The URI cannot be only `/`, but must start with `/`.
	//
	// > - This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// /checkpreload.htm
	HealthCheckURI *string `json:"HealthCheckURI,omitempty" xml:"HealthCheckURI,omitempty"`
	// The number of consecutive successful health checks required to change the health check status of a backend server from fail (unreachable) to success (reachable). Valid values: **2*	- to **10**. Default value: **3**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The idle connection timeout period. Default value: 15. Valid values: **1*	- to **60**. Unit: seconds.
	//
	// > If no access request is received within the timeout period, load balancing temporarily breaks the current connection and establishes a new connection when the next request arrives.
	//
	// example:
	//
	// 15
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// Specifies whether to enable HTTP-to-HTTPS forwarding. Valid values:
	//
	// - **on**: enables HTTP-to-HTTPS forwarding.
	//
	// - **off*	- (default): disables HTTP-to-HTTPS forwarding.
	//
	// example:
	//
	// off
	ListenerForward *string `json:"ListenerForward,omitempty" xml:"ListenerForward,omitempty"`
	// The listening port that receives requests and forwards them to backend servers. Valid values: **1*	- to **65535**.
	//
	// > Port 80 is recommended for HTTP.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8080
	ListenerPort *int32 `json:"ListenerPort,omitempty" xml:"ListenerPort,omitempty"`
	// The ID of the load balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lb-5s7crik3yo3bp03gqrbp5****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The request timeout period. Default value: 60. Valid values: **1*	- to **180**. Unit: seconds.
	//
	// > If there is no response from the backend server within the timeout period, load balancing stops waiting and returns an HTTP 504 error code to the client.
	//
	// example:
	//
	// 60
	RequestTimeout *int32 `json:"RequestTimeout,omitempty" xml:"RequestTimeout,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **wrr*	- (default): Backend servers with higher weights receive more requests.
	//
	// - **wlc**: Requests are distributed based on the weights and actual loads (connections) of backend servers. If the weights are the same, backend servers with fewer connections receive more requests.
	//
	// - **rr**: Requests are evenly distributed to backend servers in sequence.
	//
	// - **sch**: Consistent hashing based on source IP addresses. Requests from the same source IP address are distributed to the same backend server.
	//
	// - **qch**: Consistent hashing based on QUIC Connection IDs. Requests with the same QUIC Connection ID are distributed to the same backend server.
	//
	// - **iqch**: Consistent hashing based on specific three bytes of the iQUIC CID. Requests with the same 2nd to 4th bytes are distributed to the same backend server.
	//
	// example:
	//
	// wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The number of consecutive failed health checks required to change the health check status of a backend server from success (reachable) to fail (unreachable). Valid values: **2*	- to **10**. Default value: **3**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
	// Specifies whether to use the X-Forwarded-For header to retrieve the originating IP address of the client. Valid values:
	//
	// - **on**: enables the feature.
	//
	// - **off*	- (default): disables the feature.
	//
	// example:
	//
	// off
	XForwardedFor *string `json:"XForwardedFor,omitempty" xml:"XForwardedFor,omitempty"`
}

func (s CreateLoadBalancerHTTPListenerShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoadBalancerHTTPListenerShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetForwardPort() *int32 {
	return s.ForwardPort
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheck() *string {
	return s.HealthCheck
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetListenerForward() *string {
	return s.ListenerForward
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) GetXForwardedFor() *string {
	return s.XForwardedFor
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetAclIdsShrink(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetAclStatus(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetAclType(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.AclType = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetBackendServerPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.BackendServerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetDescription(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetForwardPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.ForwardPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheck(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheck = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthCheckURI(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetIdleTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.IdleTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetListenerForward(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.ListenerForward = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetListenerPort(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetLoadBalancerId(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetRequestTimeout(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.RequestTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetScheduler(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) SetXForwardedFor(v string) *CreateLoadBalancerHTTPListenerShrinkRequest {
	s.XForwardedFor = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerShrinkRequest) Validate() error {
	return dara.Validate(s)
}
