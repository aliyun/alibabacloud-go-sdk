// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoadBalancerHTTPListenerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIds(v []*string) *CreateLoadBalancerHTTPListenerRequest
	GetAclIds() []*string
	SetAclStatus(v string) *CreateLoadBalancerHTTPListenerRequest
	GetAclStatus() *string
	SetAclType(v string) *CreateLoadBalancerHTTPListenerRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetBackendServerPort() *int32
	SetDescription(v string) *CreateLoadBalancerHTTPListenerRequest
	GetDescription() *string
	SetForwardPort(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetForwardPort() *int32
	SetHealthCheck(v string) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheck() *string
	SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckMethod() *string
	SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckTimeout() *int32
	SetHealthCheckURI(v string) *CreateLoadBalancerHTTPListenerRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetHealthyThreshold() *int32
	SetIdleTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetIdleTimeout() *int32
	SetListenerForward(v string) *CreateLoadBalancerHTTPListenerRequest
	GetListenerForward() *string
	SetListenerPort(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *CreateLoadBalancerHTTPListenerRequest
	GetLoadBalancerId() *string
	SetRequestTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetRequestTimeout() *int32
	SetScheduler(v string) *CreateLoadBalancerHTTPListenerRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerRequest
	GetUnhealthyThreshold() *int32
	SetXForwardedFor(v string) *CreateLoadBalancerHTTPListenerRequest
	GetXForwardedFor() *string
}

type CreateLoadBalancerHTTPListenerRequest struct {
	// The list of access control policy group IDs to be associated. This parameter is required when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIds []*string `json:"AclIds,omitempty" xml:"AclIds,omitempty" type:"Repeated"`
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

func (s CreateLoadBalancerHTTPListenerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoadBalancerHTTPListenerRequest) GoString() string {
	return s.String()
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetAclIds() []*string {
	return s.AclIds
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetAclType() *string {
	return s.AclType
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetForwardPort() *int32 {
	return s.ForwardPort
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheck() *string {
	return s.HealthCheck
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetListenerForward() *string {
	return s.ListenerForward
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateLoadBalancerHTTPListenerRequest) GetXForwardedFor() *string {
	return s.XForwardedFor
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetAclIds(v []*string) *CreateLoadBalancerHTTPListenerRequest {
	s.AclIds = v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetAclStatus(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.AclStatus = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetAclType(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.AclType = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetBackendServerPort(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.BackendServerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetDescription(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.Description = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetForwardPort(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.ForwardPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheck(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheck = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthCheckURI(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetIdleTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.IdleTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetListenerForward(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.ListenerForward = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetListenerPort(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.ListenerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetLoadBalancerId(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetRequestTimeout(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.RequestTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetScheduler(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPListenerRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) SetXForwardedFor(v string) *CreateLoadBalancerHTTPListenerRequest {
	s.XForwardedFor = &v
	return s
}

func (s *CreateLoadBalancerHTTPListenerRequest) Validate() error {
	return dara.Validate(s)
}
