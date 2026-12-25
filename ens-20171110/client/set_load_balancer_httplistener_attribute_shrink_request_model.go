// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoadBalancerHTTPListenerAttributeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetAclType() *string
	SetDescription(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetDescription() *string
	SetHealthCheck(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheck() *string
	SetHealthCheckConnectPort(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckDomain(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckMethod() *string
	SetHealthCheckTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckTimeout() *int32
	SetHealthCheckURI(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetHealthyThreshold() *int32
	SetIdleTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetIdleTimeout() *int32
	SetListenerPort(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetLoadBalancerId() *string
	SetRequestTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetRequestTimeout() *int32
	SetScheduler(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetScheduler() *string
	SetUnhealthyThreshold(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetUnhealthyThreshold() *int32
	SetXForwardedFor(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest
	GetXForwardedFor() *string
}

type SetLoadBalancerHTTPListenerAttributeShrinkRequest struct {
	// The complete list of access control policy group IDs to associate. Specify this parameter only when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs. This list replaces the original associations instead of appending to them.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// The access control status. `on`: enables or updates access control. You must specify both `AclType` and `AclIds`. `off`: disables access control and dissociates all policy groups. Do not specify `AclType` or `AclIds`. If none of the three parameters are specified, the original access control configuration remains unchanged.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. `white`: whitelist, which allows only access from sources that match the policy group entries. `black`: blacklist, which denies access from sources that match the policy group entries. Specify this parameter only when `AclStatus` is set to `on`. This parameter is required when `AclStatus` is set to `on`.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The listener name. The name must be **1*	- to **80*	- characters in length.
	//
	// > The name cannot start with `http://` or `https://`.
	//
	// example:
	//
	// Listener description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable health checks. Valid values:
	//
	// - **on**: enabled.
	//
	// - **off**: disabled.
	//
	// example:
	//
	// on
	HealthCheck *string `json:"HealthCheck,omitempty" xml:"HealthCheck,omitempty"`
	// The port used for health checks. Valid values: **1*	- to **65535**. If this parameter is not configured in Settings, the backend service port (BackendServerPort) is used.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 65500
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The domain name used for health checks.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// www.aliyundoc.com
	HealthCheckDomain *string `json:"HealthCheckDomain,omitempty" xml:"HealthCheckDomain,omitempty"`
	// The HTTP status code that indicates a successful health check. Valid values:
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
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Unit: seconds.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 2
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The health check method for the HTTP listener. Valid values:
	//
	// - **head**.
	//
	// - **get**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// head
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The amount of time to wait for a response from a health check. If the backend ECS instance does not respond within the specified time, the health check fails.
	//
	// - Default value: 5 seconds.
	//
	// - Valid values: **1*	- to **300**.
	//
	// - Unit: seconds.
	//
	// > - This parameter takes effect only when HealthCheck is set to on.
	//
	// >- If the value of HealthCheckTimeout is less than the value of HealthCheckInterval, HealthCheckTimeout becomes ineffective and the timeout period equals the value of HealthCheckInterval.
	//
	// example:
	//
	// 5
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The URI used for health checks. The URI must be **1*	- to **80*	- characters in length.
	//
	// > - The URI cannot be only `/` but must start with `/`.
	//
	// >- This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// /checkpreload.htm
	HealthCheckURI *string `json:"HealthCheckURI,omitempty" xml:"HealthCheckURI,omitempty"`
	// The number of consecutive successful health checks required before a backend server is declared healthy (changing the status from fail to success). Valid values: **2*	- to **10**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The idle connection timeout period. Default value: 15 seconds. Valid values: **1*	- to **60**. Unit: seconds.
	//
	// > If no access request is received within the timeout period, the load balancing instance temporarily breaks the current connection and re-establishes a new connection when the next request arrives.
	//
	// example:
	//
	// 15
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// The listener port whose attributes you want to modify. Valid values: **1*	- to **65535**.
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
	// lb-5snthcyu1x10g7tywj7iu****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The request timeout period. Default value: 60 seconds. Valid values: **1*	- to **180**. Unit: seconds.
	//
	// > If no response is received from the backend server within the timeout period, the load balancing instance stops waiting and returns an HTTP 504 error code to the client.
	//
	// example:
	//
	// 60
	RequestTimeout *int32 `json:"RequestTimeout,omitempty" xml:"RequestTimeout,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **wrr**: Backend servers with higher weights are polled more frequently.
	//
	// - **wlc**: Requests are distributed based on the weight and actual load (number of connections) of each backend server. When the weights are the same, backend servers with fewer connections are polled more frequently.
	//
	// - **rr**: Requests are distributed to backend servers in sequence.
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
	// The number of consecutive failed health checks required before a backend server is declared unhealthy (changing the status from success to fail). Valid values: **2*	- to **10**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
	// Specifies whether to use the X-Forwarded-For header to retrieve the originating IP address of the client. Valid values:
	//
	// - **on*	- (default): enabled.
	//
	// - **off**: disabled.
	//
	// example:
	//
	// on
	XForwardedFor *string `json:"XForwardedFor,omitempty" xml:"XForwardedFor,omitempty"`
}

func (s SetLoadBalancerHTTPListenerAttributeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLoadBalancerHTTPListenerAttributeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheck() *string {
	return s.HealthCheck
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) GetXForwardedFor() *string {
	return s.XForwardedFor
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetAclIdsShrink(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetAclStatus(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetAclType(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.AclType = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetDescription(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.Description = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheck(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheck = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckConnectPort(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckDomain(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckHttpCode(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckInterval(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckMethod(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthCheckURI(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetHealthyThreshold(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetIdleTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.IdleTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetListenerPort(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetLoadBalancerId(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetRequestTimeout(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.RequestTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetScheduler(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetUnhealthyThreshold(v int32) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) SetXForwardedFor(v string) *SetLoadBalancerHTTPListenerAttributeShrinkRequest {
	s.XForwardedFor = &v
	return s
}

func (s *SetLoadBalancerHTTPListenerAttributeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
