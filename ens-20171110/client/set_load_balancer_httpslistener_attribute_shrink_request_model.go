// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoadBalancerHTTPSListenerAttributeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetAclType() *string
	SetDescription(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetDescription() *string
	SetHealthCheck(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheck() *string
	SetHealthCheckConnectPort(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckDomain(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckMethod() *string
	SetHealthCheckTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckTimeout() *int32
	SetHealthCheckURI(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetHealthyThreshold() *int32
	SetIdleTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetIdleTimeout() *int32
	SetListenerPort(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetLoadBalancerId() *string
	SetRequestTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetRequestTimeout() *int32
	SetScheduler(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetScheduler() *string
	SetServerCertificateId(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetServerCertificateId() *string
	SetUnhealthyThreshold(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest
	GetUnhealthyThreshold() *int32
}

type SetLoadBalancerHTTPSListenerAttributeShrinkRequest struct {
	// The complete list of access control policy group IDs to associate. Specify this parameter only when `AclStatus` is set to `on`. You must specify 1 to 3 different policy group IDs. This list completely replaces the original associations rather than appending to them.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// The access control switch. Valid values: `on`: enables or updates access control. You must also specify `AclType` and `AclIds`. `off`: disables access control and dissociates all policy groups. Do not specify `AclType` or `AclIds`. If none of the three parameters are specified, the original access control configuration remains unchanged.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The access control type. Valid values: `white`: whitelist. Only access from sources that match the policy group entries is allowed. `black`: blacklist. Access from sources that match the policy group entries is denied. This parameter is required and can only be specified when `AclStatus` is set to `on`.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The name of the listener. The name must be **1*	- to **80*	- characters in length.
	//
	// > It cannot start with `http://` or `https://`.
	//
	// example:
	//
	// Listener description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable the health check. Valid values:
	//
	// - **on**: enables the health check.
	//
	// - **off**: disables the health check.
	//
	// example:
	//
	// on
	HealthCheck *string `json:"HealthCheck,omitempty" xml:"HealthCheck,omitempty"`
	// The port used for health checks. Valid values: **1*	- to **65535**. If the Settings for this parameter are not specified, the backend service port (BackendServerPort) is used.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 7001
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The domain name used for health checks.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// www.example.com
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
	// The interval between two consecutive health checks. Valid values: **1*	- to **50**. Unit: seconds.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 2
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The HTTP method used for health checks. Valid values:
	//
	// - **head*	- (default): requests only the header of the page.
	//
	// - **get**: requests the specified page information and returns the entity body.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// get
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The timeout period for a health check response. If a backend server does not respond within the specified timeout period, the health check fails.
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
	// 9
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
	// The number of consecutive successful health checks that must occur before the health check status of a backend server changes from fail (unreachable) to success (reachable). Valid values: **2*	- to **10**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The idle connection timeout period. Default value: 15. Valid values: **1*	- to **60**. Unit: seconds.
	//
	// > If there is no access request within the timeout period, load balancing temporarily breaks the current connection until a new connection is established when the next request arrives.
	//
	// example:
	//
	// 15
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// The frontend port of the listener whose attributes you want to modify. Valid values: **1*	- to **65535**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10002
	ListenerPort *int32 `json:"ListenerPort,omitempty" xml:"ListenerPort,omitempty"`
	// The ID of the load balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lb-5snthcyu1x10g7tywj7iu****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The request timeout period. Default value: 60. Valid values: **1*	- to **180**. Unit: seconds.
	//
	// > If a backend server does not send a response within the timeout period, load balancing stops waiting and returns an HTTP 504 error code to the client.
	//
	// example:
	//
	// 60
	RequestTimeout *int32 `json:"RequestTimeout,omitempty" xml:"RequestTimeout,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **wrr**: Backend servers with higher weights receive more requests.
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
	// The ID of the server certificate.
	//
	// example:
	//
	// 6027667
	ServerCertificateId *string `json:"ServerCertificateId,omitempty" xml:"ServerCertificateId,omitempty"`
	// The number of consecutive failed health checks that must occur before the health check status of a backend server changes from success (reachable) to fail (unreachable). Valid values: **2*	- to **10**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s SetLoadBalancerHTTPSListenerAttributeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheck() *string {
	return s.HealthCheck
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetServerCertificateId() *string {
	return s.ServerCertificateId
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetAclIdsShrink(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetAclStatus(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetAclType(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.AclType = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetDescription(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.Description = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheck(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheck = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckConnectPort(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckDomain(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckHttpCode(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckInterval(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckMethod(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthCheckURI(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetHealthyThreshold(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetIdleTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.IdleTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetListenerPort(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetLoadBalancerId(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetRequestTimeout(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.RequestTimeout = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetScheduler(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetServerCertificateId(v string) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.ServerCertificateId = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) SetUnhealthyThreshold(v int32) *SetLoadBalancerHTTPSListenerAttributeShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *SetLoadBalancerHTTPSListenerAttributeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
