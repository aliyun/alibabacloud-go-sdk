// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoadBalancerHTTPSListenerShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIdsShrink(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetAclIdsShrink() *string
	SetAclStatus(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetAclStatus() *string
	SetAclType(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetAclType() *string
	SetBackendServerPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetBackendServerPort() *int32
	SetCookie(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetCookie() *string
	SetCookieTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetCookieTimeout() *int32
	SetDescription(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetDescription() *string
	SetForwardPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetForwardPort() *int32
	SetHealthCheck(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheck() *string
	SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckDomain() *string
	SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckHttpCode() *string
	SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckMethod() *string
	SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckTimeout() *int32
	SetHealthCheckURI(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthCheckURI() *string
	SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetHealthyThreshold() *int32
	SetIdleTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetIdleTimeout() *int32
	SetListenerForward(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetListenerForward() *string
	SetListenerPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetListenerPort() *int32
	SetLoadBalancerId(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetLoadBalancerId() *string
	SetRequestTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetRequestTimeout() *int32
	SetScheduler(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetScheduler() *string
	SetServerCertificateId(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetServerCertificateId() *string
	SetStickySessionType(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetStickySessionType() *string
	SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest
	GetUnhealthyThreshold() *int32
}

type CreateLoadBalancerHTTPSListenerShrinkRequest struct {
	// The IDs of the access control policy groups to be associated. This parameter is required when AclStatus is set to on. You must specify 1 to 3 different policy group IDs.
	//
	// example:
	//
	// ["lbacl-5l6z7htcvy5hjrrfap2gt9vxb"]
	AclIdsShrink *string `json:"AclIds,omitempty" xml:"AclIds,omitempty"`
	// Specifies whether to enable access control. Valid values: on: enables access control. You must also specify AclType and AclIds. off: disables access control. This is the default value.
	//
	// example:
	//
	// on
	AclStatus *string `json:"AclStatus,omitempty" xml:"AclStatus,omitempty"`
	// The type of access control. Valid values: white: whitelist. Only requests from sources that match the entries in the policy group are allowed. black: blacklist. Requests from sources that match the entries in the policy group are denied. This parameter is required when AclStatus is set to on.
	//
	// example:
	//
	// white
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The backend port used by the load balancing instance. Valid values: **1*	- to **65535**.
	//
	// example:
	//
	// 8080
	BackendServerPort *int32 `json:"BackendServerPort,omitempty" xml:"BackendServerPort,omitempty"`
	// The cookie configured on the server. The cookie must be **1*	- to **200*	- characters in length and can contain only ASCII letters and digits.
	//
	// > This parameter is required when StickySession is set to on and StickySessionType is set to server.
	//
	// example:
	//
	// example
	Cookie *string `json:"Cookie,omitempty" xml:"Cookie,omitempty"`
	// The timeout period of the cookie. Valid values: **1*	- to **86400**. Unit: seconds.
	//
	// > This parameter is required when StickySession is set to on and StickySessionType is set to insert.
	//
	// example:
	//
	// 100
	CookieTimeout *int32 `json:"CookieTimeout,omitempty" xml:"CookieTimeout,omitempty"`
	// The description of the listener. The description must be **1*	- to **80*	- characters in length.
	//
	// > The description cannot start with `http://` or `https://`.
	//
	// example:
	//
	// Listener description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The redirection port used to forward HTTP requests to HTTPS.
	//
	// example:
	//
	// 443
	ForwardPort *int32 `json:"ForwardPort,omitempty" xml:"ForwardPort,omitempty"`
	// Specifies whether to enable the health check. Valid values:
	//
	// - **on**: enables the health check.
	//
	// - **off**: disables the health check.
	//
	// This parameter is required.
	//
	// example:
	//
	// on
	HealthCheck *string `json:"HealthCheck,omitempty" xml:"HealthCheck,omitempty"`
	// The port used for the health check. Valid values: **1*	- to **65535**. If you do not set this parameter, the backend service port (BackendServerPort) is used.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 11
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The domain name used for the health check.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// example.com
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
	// The health check method used for HTTP health checks. Valid values:
	//
	// - **head**: requests only the header of the page. This is the default value.
	//
	// - **get**: requests the specified page information and returns the entity body.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// head
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The timeout period for receiving a response from a health check. If a backend ENS instance does not respond within the specified timeout period, the health check fails.
	//
	// - Default value: 5 seconds.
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
	// The URI used for the health check. The URI must be **1*	- to **80*	- characters in length.
	//
	// > The URI cannot be only `/`, but must start with `/`.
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
	// The idle connection timeout period. Default value: 15 seconds. Valid values: **1*	- to **60**. Unit: seconds.
	//
	// > If there is no access request within the timeout period, load balancing temporarily breaks the current connection and establishes a new connection when the next request arrives.
	//
	// example:
	//
	// 15
	IdleTimeout *int32 `json:"IdleTimeout,omitempty" xml:"IdleTimeout,omitempty"`
	// Specifies whether to enable HTTP-to-HTTPS forwarding. Valid values:
	//
	// - **on**: enables HTTP-to-HTTPS forwarding.
	//
	// - **off**: disables HTTP-to-HTTPS forwarding. This is the default value.
	//
	// example:
	//
	// off
	ListenerForward *string `json:"ListenerForward,omitempty" xml:"ListenerForward,omitempty"`
	// The listening port that receives requests and forwards them to backend servers. Valid values: **1*	- to **65535**.
	//
	// > Port 443 is recommended for HTTPS.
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
	// lb-5s8w63yydi59w7klaikam****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The request timeout period. Default value: 60 seconds. Valid values: **1*	- to **180**. Unit: seconds.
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
	// - **wlc**: Requests are distributed based on the weights and actual loads (connections) of backend servers. If weights are the same, backend servers with fewer connections receive more requests.
	//
	// - **rr**: Requests are evenly and sequentially distributed to backend servers.
	//
	// - **sch**: Consistent hashing based on source IP addresses. Requests from the same source IP address are distributed to the same backend server.
	//
	// - **qch**: Consistent hashing based on QUIC Connection IDs. Requests with the same QUIC Connection ID are distributed to the same backend server.
	//
	// - **iqch**: Consistent hashing based on specific three bytes of the iQUIC CID. Requests with the same second to fourth bytes are distributed to the same backend server.
	//
	// example:
	//
	// wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The ID of the server certificate.
	//
	// The certificate must be uploaded to a service that supports certificate management to obtain the ID. You can upload the server certificate by calling UploadServerCertificate in the load balancing (SLB) console, or upload the certificate in Certificate Management Service (CAS) to obtain the CertId. ENS does not provide certificate management operations.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60276**
	ServerCertificateId *string `json:"ServerCertificateId,omitempty" xml:"ServerCertificateId,omitempty"`
	// The method used to handle cookies. Valid values:
	//
	// - **insert**: inserts a cookie. When a client accesses load balancing for the first time, load balancing inserts a cookie (SERVERID) into the HTTP or HTTPS response. When the client accesses load balancing again with this cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// - **server**: rewrites a cookie. When load balancing detects a user-defined cookie, it rewrites the original cookie. When the client accesses load balancing again with the new cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// > This parameter is required when StickySession is set to on.
	//
	// example:
	//
	// insert
	StickySessionType *string `json:"StickySessionType,omitempty" xml:"StickySessionType,omitempty"`
	// The number of consecutive failed health checks required to change the health check status of a backend server from success (reachable) to fail (unreachable). Valid values: **2*	- to **10**. Default value: **3**.
	//
	// > This parameter takes effect only when HealthCheck is set to on.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s CreateLoadBalancerHTTPSListenerShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoadBalancerHTTPSListenerShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetAclIdsShrink() *string {
	return s.AclIdsShrink
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetAclStatus() *string {
	return s.AclStatus
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetAclType() *string {
	return s.AclType
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetBackendServerPort() *int32 {
	return s.BackendServerPort
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetCookie() *string {
	return s.Cookie
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetCookieTimeout() *int32 {
	return s.CookieTimeout
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetForwardPort() *int32 {
	return s.ForwardPort
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheck() *string {
	return s.HealthCheck
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckDomain() *string {
	return s.HealthCheckDomain
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckHttpCode() *string {
	return s.HealthCheckHttpCode
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthCheckURI() *string {
	return s.HealthCheckURI
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetIdleTimeout() *int32 {
	return s.IdleTimeout
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetListenerForward() *string {
	return s.ListenerForward
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetRequestTimeout() *int32 {
	return s.RequestTimeout
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetServerCertificateId() *string {
	return s.ServerCertificateId
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetStickySessionType() *string {
	return s.StickySessionType
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetAclIdsShrink(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.AclIdsShrink = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetAclStatus(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.AclStatus = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetAclType(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.AclType = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetBackendServerPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.BackendServerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetCookie(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.Cookie = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetCookieTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.CookieTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetDescription(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetForwardPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.ForwardPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheck(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheck = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckConnectPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckDomain(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckDomain = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckHttpCode(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckHttpCode = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckInterval(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckMethod(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthCheckURI(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthCheckURI = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetHealthyThreshold(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetIdleTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.IdleTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetListenerForward(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.ListenerForward = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetListenerPort(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.ListenerPort = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetLoadBalancerId(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetRequestTimeout(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.RequestTimeout = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetScheduler(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetServerCertificateId(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.ServerCertificateId = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetStickySessionType(v string) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.StickySessionType = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) SetUnhealthyThreshold(v int32) *CreateLoadBalancerHTTPSListenerShrinkRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateLoadBalancerHTTPSListenerShrinkRequest) Validate() error {
	return dara.Validate(s)
}
