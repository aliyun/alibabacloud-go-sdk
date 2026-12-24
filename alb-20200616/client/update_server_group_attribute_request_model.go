// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateServerGroupAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateServerGroupAttributeRequest
	GetClientToken() *string
	SetConnectionDrainConfig(v *UpdateServerGroupAttributeRequestConnectionDrainConfig) *UpdateServerGroupAttributeRequest
	GetConnectionDrainConfig() *UpdateServerGroupAttributeRequestConnectionDrainConfig
	SetConnectionSettings(v []*UpdateServerGroupAttributeRequestConnectionSettings) *UpdateServerGroupAttributeRequest
	GetConnectionSettings() []*UpdateServerGroupAttributeRequestConnectionSettings
	SetCrossZoneEnabled(v bool) *UpdateServerGroupAttributeRequest
	GetCrossZoneEnabled() *bool
	SetDryRun(v bool) *UpdateServerGroupAttributeRequest
	GetDryRun() *bool
	SetHealthCheckConfig(v *UpdateServerGroupAttributeRequestHealthCheckConfig) *UpdateServerGroupAttributeRequest
	GetHealthCheckConfig() *UpdateServerGroupAttributeRequestHealthCheckConfig
	SetIpVersionAffinityMode(v string) *UpdateServerGroupAttributeRequest
	GetIpVersionAffinityMode() *string
	SetIpv6Enabled(v bool) *UpdateServerGroupAttributeRequest
	GetIpv6Enabled() *bool
	SetScheduler(v string) *UpdateServerGroupAttributeRequest
	GetScheduler() *string
	SetServerGroupId(v string) *UpdateServerGroupAttributeRequest
	GetServerGroupId() *string
	SetServerGroupName(v string) *UpdateServerGroupAttributeRequest
	GetServerGroupName() *string
	SetServiceName(v string) *UpdateServerGroupAttributeRequest
	GetServiceName() *string
	SetSlowStartConfig(v *UpdateServerGroupAttributeRequestSlowStartConfig) *UpdateServerGroupAttributeRequest
	GetSlowStartConfig() *UpdateServerGroupAttributeRequestSlowStartConfig
	SetStickySessionConfig(v *UpdateServerGroupAttributeRequestStickySessionConfig) *UpdateServerGroupAttributeRequest
	GetStickySessionConfig() *UpdateServerGroupAttributeRequestStickySessionConfig
	SetUchConfig(v *UpdateServerGroupAttributeRequestUchConfig) *UpdateServerGroupAttributeRequest
	GetUchConfig() *UpdateServerGroupAttributeRequestUchConfig
	SetUpstreamKeepaliveEnabled(v bool) *UpdateServerGroupAttributeRequest
	GetUpstreamKeepaliveEnabled() *bool
}

type UpdateServerGroupAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must make sure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request may be different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The connection draining configuration.
	//
	// After you enable connection draining, load balancing enables normal transmission of existing connections within a specified period of time after a backend server is removed or a health check fails.
	//
	// >
	//
	// > - Basic Edition instances do not support connection draining. Only Standard Edition and WAF-enhanced Edition instances support it.
	//
	// > - Server groups of the server type and IP type support connection draining. Function Compute types do not support it.
	ConnectionDrainConfig *UpdateServerGroupAttributeRequestConnectionDrainConfig `json:"ConnectionDrainConfig,omitempty" xml:"ConnectionDrainConfig,omitempty" type:"Struct"`
	// The server group connection settings.
	ConnectionSettings []*UpdateServerGroupAttributeRequestConnectionSettings `json:"ConnectionSettings,omitempty" xml:"ConnectionSettings,omitempty" type:"Repeated"`
	// Specifies whether to enable cross-AZ load balancing for the server group. Valid values:
	//
	// - **true**: enables cross-AZ load balancing (default).
	//
	// - **false**: disables cross-AZ load balancing.
	//
	// >
	//
	// > - Basic Edition instances do not support attaching server groups with cross-AZ load balancing disabled. Only Standard Edition and WAF-enhanced Edition instances support it.
	//
	// > - Server groups of the server type and IP type support disabling cross-AZ load balancing. Function Compute types do not support it.
	//
	// > - When cross-AZ load balancing is disabled, session persistence cannot be enabled.
	//
	// example:
	//
	// true
	CrossZoneEnabled *bool `json:"CrossZoneEnabled,omitempty" xml:"CrossZoneEnabled,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: prechecks the request without modifying the resources. The system checks whether the required parameters are specified, the request format, and the service limits. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends the request. If the request passes the precheck, the HTTP `2xx` status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The health check configuration struct.
	HealthCheckConfig *UpdateServerGroupAttributeRequestHealthCheckConfig `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty" type:"Struct"`
	// The IP version affinity mode. Valid values:
	//
	// - NonAffinity (default): non-affinity mode.
	//
	// - Affinity: affinity mode.
	//
	// This parameter takes effect only when Ipv6Enabled is set to true.
	//
	// example:
	//
	// Affinity
	IpVersionAffinityMode *string `json:"IpVersionAffinityMode,omitempty" xml:"IpVersionAffinityMode,omitempty"`
	// Specifies whether to enable IPv6.
	Ipv6Enabled *bool `json:"Ipv6Enabled,omitempty" xml:"Ipv6Enabled,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **Wrr**: weighted round-robin. Backend servers with higher weights receive more requests.
	//
	// - **Wlc**: weighted least connections. Requests are distributed based on the weights and actual loads (number of connections) of backend servers. If the weights are the same, backend servers with fewer connections receive more requests.
	//
	// - **Sch**: consistent hashing. Requests with the same hash factor are scheduled to the same backend server. If the UchConfig parameter is not configured, the default hash factor is the source IP address, and requests from the same source IP address are distributed to the same backend server. If the UchConfig parameter is configured, the hash factor is the URL parameter, and requests with the same URL parameter are distributed to the same backend server.
	//
	// example:
	//
	// Wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The ID of the server group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgp-atstuj3rtop****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The name of the server group. The name must be 2 to 128 characters in length and can contain letters, digits, periods (.), underscores (_), hyphens (-), and spaces. It must start with a letter, a Chinese character, or a digit.
	//
	// example:
	//
	// test
	ServerGroupName *string `json:"ServerGroupName,omitempty" xml:"ServerGroupName,omitempty"`
	// The name of the `K8s Service` that corresponds to the server group. This parameter applies only to ALB Ingress scenarios.
	//
	// example:
	//
	// test2
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The slow start configuration.
	//
	// After you enable slow start, the number of requests forwarded to newly added backend servers in the backend server group linearly increases within the specified warm-up period.
	//
	// >
	//
	// > - Basic Edition instances do not support slow start. Only Standard Edition and WAF-enhanced Edition instances support it.
	//
	// > - Server groups of the server type and IP type support slow start. Function Compute types do not support it.
	//
	// > - Slow start can only be enabled when the backend scheduling algorithm is the weighted round-robin algorithm.
	SlowStartConfig *UpdateServerGroupAttributeRequestSlowStartConfig `json:"SlowStartConfig,omitempty" xml:"SlowStartConfig,omitempty" type:"Struct"`
	// The session persistence configuration struct.
	StickySessionConfig *UpdateServerGroupAttributeRequestStickySessionConfig `json:"StickySessionConfig,omitempty" xml:"StickySessionConfig,omitempty" type:"Struct"`
	// The URL consistent hashing parameter settings.
	UchConfig *UpdateServerGroupAttributeRequestUchConfig `json:"UchConfig,omitempty" xml:"UchConfig,omitempty" type:"Struct"`
	// Specifies whether to enable backend keep-alive.
	//
	// - **true**: enables backend keep-alive.
	//
	// - **false**: disables backend keep-alive.
	//
	// example:
	//
	// false
	UpstreamKeepaliveEnabled *bool `json:"UpstreamKeepaliveEnabled,omitempty" xml:"UpstreamKeepaliveEnabled,omitempty"`
}

func (s UpdateServerGroupAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateServerGroupAttributeRequest) GetConnectionDrainConfig() *UpdateServerGroupAttributeRequestConnectionDrainConfig {
	return s.ConnectionDrainConfig
}

func (s *UpdateServerGroupAttributeRequest) GetConnectionSettings() []*UpdateServerGroupAttributeRequestConnectionSettings {
	return s.ConnectionSettings
}

func (s *UpdateServerGroupAttributeRequest) GetCrossZoneEnabled() *bool {
	return s.CrossZoneEnabled
}

func (s *UpdateServerGroupAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateServerGroupAttributeRequest) GetHealthCheckConfig() *UpdateServerGroupAttributeRequestHealthCheckConfig {
	return s.HealthCheckConfig
}

func (s *UpdateServerGroupAttributeRequest) GetIpVersionAffinityMode() *string {
	return s.IpVersionAffinityMode
}

func (s *UpdateServerGroupAttributeRequest) GetIpv6Enabled() *bool {
	return s.Ipv6Enabled
}

func (s *UpdateServerGroupAttributeRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *UpdateServerGroupAttributeRequest) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *UpdateServerGroupAttributeRequest) GetServerGroupName() *string {
	return s.ServerGroupName
}

func (s *UpdateServerGroupAttributeRequest) GetServiceName() *string {
	return s.ServiceName
}

func (s *UpdateServerGroupAttributeRequest) GetSlowStartConfig() *UpdateServerGroupAttributeRequestSlowStartConfig {
	return s.SlowStartConfig
}

func (s *UpdateServerGroupAttributeRequest) GetStickySessionConfig() *UpdateServerGroupAttributeRequestStickySessionConfig {
	return s.StickySessionConfig
}

func (s *UpdateServerGroupAttributeRequest) GetUchConfig() *UpdateServerGroupAttributeRequestUchConfig {
	return s.UchConfig
}

func (s *UpdateServerGroupAttributeRequest) GetUpstreamKeepaliveEnabled() *bool {
	return s.UpstreamKeepaliveEnabled
}

func (s *UpdateServerGroupAttributeRequest) SetClientToken(v string) *UpdateServerGroupAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetConnectionDrainConfig(v *UpdateServerGroupAttributeRequestConnectionDrainConfig) *UpdateServerGroupAttributeRequest {
	s.ConnectionDrainConfig = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetConnectionSettings(v []*UpdateServerGroupAttributeRequestConnectionSettings) *UpdateServerGroupAttributeRequest {
	s.ConnectionSettings = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetCrossZoneEnabled(v bool) *UpdateServerGroupAttributeRequest {
	s.CrossZoneEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetDryRun(v bool) *UpdateServerGroupAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetHealthCheckConfig(v *UpdateServerGroupAttributeRequestHealthCheckConfig) *UpdateServerGroupAttributeRequest {
	s.HealthCheckConfig = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetIpVersionAffinityMode(v string) *UpdateServerGroupAttributeRequest {
	s.IpVersionAffinityMode = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetIpv6Enabled(v bool) *UpdateServerGroupAttributeRequest {
	s.Ipv6Enabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetScheduler(v string) *UpdateServerGroupAttributeRequest {
	s.Scheduler = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetServerGroupId(v string) *UpdateServerGroupAttributeRequest {
	s.ServerGroupId = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetServerGroupName(v string) *UpdateServerGroupAttributeRequest {
	s.ServerGroupName = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetServiceName(v string) *UpdateServerGroupAttributeRequest {
	s.ServiceName = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetSlowStartConfig(v *UpdateServerGroupAttributeRequestSlowStartConfig) *UpdateServerGroupAttributeRequest {
	s.SlowStartConfig = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetStickySessionConfig(v *UpdateServerGroupAttributeRequestStickySessionConfig) *UpdateServerGroupAttributeRequest {
	s.StickySessionConfig = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetUchConfig(v *UpdateServerGroupAttributeRequestUchConfig) *UpdateServerGroupAttributeRequest {
	s.UchConfig = v
	return s
}

func (s *UpdateServerGroupAttributeRequest) SetUpstreamKeepaliveEnabled(v bool) *UpdateServerGroupAttributeRequest {
	s.UpstreamKeepaliveEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequest) Validate() error {
	if s.ConnectionDrainConfig != nil {
		if err := s.ConnectionDrainConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ConnectionSettings != nil {
		for _, item := range s.ConnectionSettings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.HealthCheckConfig != nil {
		if err := s.HealthCheckConfig.Validate(); err != nil {
			return err
		}
	}
	if s.SlowStartConfig != nil {
		if err := s.SlowStartConfig.Validate(); err != nil {
			return err
		}
	}
	if s.StickySessionConfig != nil {
		if err := s.StickySessionConfig.Validate(); err != nil {
			return err
		}
	}
	if s.UchConfig != nil {
		if err := s.UchConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateServerGroupAttributeRequestConnectionDrainConfig struct {
	// Specifies whether to enable connection draining.
	//
	// - **true**: enables connection draining.
	//
	// - **false**: disables connection draining.
	//
	// example:
	//
	// false
	ConnectionDrainEnabled *bool `json:"ConnectionDrainEnabled,omitempty" xml:"ConnectionDrainEnabled,omitempty"`
	// The connection draining timeout period.
	//
	// Valid values: **0*	- to **900**.
	//
	// example:
	//
	// 300
	ConnectionDrainTimeout *int32 `json:"ConnectionDrainTimeout,omitempty" xml:"ConnectionDrainTimeout,omitempty"`
}

func (s UpdateServerGroupAttributeRequestConnectionDrainConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestConnectionDrainConfig) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestConnectionDrainConfig) GetConnectionDrainEnabled() *bool {
	return s.ConnectionDrainEnabled
}

func (s *UpdateServerGroupAttributeRequestConnectionDrainConfig) GetConnectionDrainTimeout() *int32 {
	return s.ConnectionDrainTimeout
}

func (s *UpdateServerGroupAttributeRequestConnectionDrainConfig) SetConnectionDrainEnabled(v bool) *UpdateServerGroupAttributeRequestConnectionDrainConfig {
	s.ConnectionDrainEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestConnectionDrainConfig) SetConnectionDrainTimeout(v int32) *UpdateServerGroupAttributeRequestConnectionDrainConfig {
	s.ConnectionDrainTimeout = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestConnectionDrainConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServerGroupAttributeRequestConnectionSettings struct {
	// The name of the supported setting. Maximum length: 256 characters. Valid values:
	//
	// - **RequestTimeout**: The request timeout period. This specifies the timeout period for Application Load Balancer (ALB) to read a response from the backend server. This timeout period applies only between two consecutive read operations, not the entire response transmission procedure. If the backend server does not respond within the timeout period, the load balancer stops waiting and returns an HTTP 504 error code to the client.
	//
	// > You can apply for a quota increase to extend the request timeout period to a maximum of 3,600 seconds.
	//
	// example:
	//
	// RequestTimeout
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the setting. Maximum length: 1,024 characters. Valid values:
	//
	// - **RequestTimeout**: 1 to 600. Unit: seconds. Default value: the request timeout period at the listener level.
	//
	// example:
	//
	// 600
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UpdateServerGroupAttributeRequestConnectionSettings) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestConnectionSettings) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestConnectionSettings) GetKey() *string {
	return s.Key
}

func (s *UpdateServerGroupAttributeRequestConnectionSettings) GetValue() *string {
	return s.Value
}

func (s *UpdateServerGroupAttributeRequestConnectionSettings) SetKey(v string) *UpdateServerGroupAttributeRequestConnectionSettings {
	s.Key = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestConnectionSettings) SetValue(v string) *UpdateServerGroupAttributeRequestConnectionSettings {
	s.Value = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestConnectionSettings) Validate() error {
	return dara.Validate(s)
}

type UpdateServerGroupAttributeRequestHealthCheckConfig struct {
	// The list of normal status codes for health checks.
	HealthCheckCodes []*string `json:"HealthCheckCodes,omitempty" xml:"HealthCheckCodes,omitempty" type:"Repeated"`
	// The port of the backend server for the health check.
	//
	// Valid values: **0*	- to **65535**.
	//
	// A value of **0*	- indicates that the port of the backend server is used for the health check.
	//
	// > The parameter settings take effect only when **HealthCheckEnabled*	- is **true*	- for the current server group.
	//
	// example:
	//
	// 80
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// Specifies whether to enable health checks. Valid values:
	//
	// - **true**: enables health checks.
	//
	// - **false**: disables health checks.
	//
	// example:
	//
	// true
	HealthCheckEnabled *bool `json:"HealthCheckEnabled,omitempty" xml:"HealthCheckEnabled,omitempty"`
	// The domain name that is used for health checks.
	//
	// - **Use the internal IP address of the backend server*	- (default): The internal IP address of the backend server is used as the domain name for health checks.
	//
	// - **Specify a domain name**: Enter a domain name.
	//
	//   - The domain name must be 1 to 80 characters in length.
	//
	//   - It can contain lowercase letters, digits, hyphens (-), and periods (.).
	//
	//   - It must contain at least one period (.), and cannot start or end with a period (.).
	//
	//   - The rightmost domain label can contain only letters, and cannot contain digits or hyphens (-).
	//
	//   - It cannot start or end with a hyphen (-).
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// example.com
	HealthCheckHost *string `json:"HealthCheckHost,omitempty" xml:"HealthCheckHost,omitempty"`
	// The HTTP version for health checks. Valid values:
	//
	// - **HTTP1.0**
	//
	// - **HTTP1.1**
	//
	// > This parameter takes effect only when **HealthCheckEnabled*	- is set to true and **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS*	- for the server group.
	//
	// example:
	//
	// HTTP1.1
	HealthCheckHttpVersion *string `json:"HealthCheckHttpVersion,omitempty" xml:"HealthCheckHttpVersion,omitempty"`
	// The time interval for the health check. Unit: seconds.
	//
	// Valid values: **1*	- to **50**.
	//
	// > The parameter settings take effect only when **HealthCheckEnabled*	- is **true*	- for the current server group.
	//
	// example:
	//
	// 5
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The HTTP method that is used for health checks. Valid values:
	//
	// - **GET**: If the length of the response packet exceeds 8 KB, the packet is truncated. However, the truncation does not affect the health check result.
	//
	// - **POST**: By default, gRPC listeners use the POST method for health checks.
	//
	// - **HEAD**: By default, HTTP and HTTPS listeners use the HEAD method for health checks.
	//
	// > This parameter takes effect only when **HealthCheckEnabled*	- is set to true and **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC*	- for the server group.
	//
	// example:
	//
	// HEAD
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The path of the forwarding rule for the health check.
	//
	// The value must be 1 to 80 characters in length and can contain only letters, digits, and the following special characters: `-/.%?#&=` and `_;~!()*[]@$^:\",+`. The URL must start with `/`.
	//
	// > This parameter takes effect only when **HealthCheckEnabled*	- is **true*	- and **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS*	- for the current server group.
	//
	// example:
	//
	// /test/index.html
	HealthCheckPath *string `json:"HealthCheckPath,omitempty" xml:"HealthCheckPath,omitempty"`
	// The health check protocol. Valid values:
	//
	// - **HTTP**: sends HEAD or GET requests for impersonation of browser access behavior to check whether the server application is healthy.
	//
	// - **HTTPS**: sends HEAD or GET requests for impersonation of browser access behavior to check whether the server application is healthy. (Data is encrypted, making it more secure than HTTP.)
	//
	// - **TCP**: sends SYN handshake packets to check whether the server port is alive.
	//
	// - **gRPC**: sends POST or GET requests to check whether the server application is healthy.
	//
	// example:
	//
	// HTTP
	HealthCheckProtocol *string `json:"HealthCheckProtocol,omitempty" xml:"HealthCheckProtocol,omitempty"`
	// The timeout period to accept a response from a health check. If the backend ECS instance does not respond correctly within the specified time, the health check is determined as failed. Unit: seconds.
	//
	// Valid values: **1*	- to **300**.
	//
	// > The parameter settings take effect only when **HealthCheckEnabled*	- is **true*	- for the current server group.
	//
	// example:
	//
	// 3
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The number of consecutive successful health checks that must occur before the health check status of a backend server changes from **fail*	- to **success**.
	//
	// Valid values: **2*	- to **10**.
	//
	// example:
	//
	// 4
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The number of consecutive failed health checks that must occur before the health check status of a backend server changes from **success*	- to **fail**.
	//
	// Valid values: **2*	- to **10**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s UpdateServerGroupAttributeRequestHealthCheckConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestHealthCheckConfig) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckCodes() []*string {
	return s.HealthCheckCodes
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckEnabled() *bool {
	return s.HealthCheckEnabled
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckHost() *string {
	return s.HealthCheckHost
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckHttpVersion() *string {
	return s.HealthCheckHttpVersion
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckPath() *string {
	return s.HealthCheckPath
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckProtocol() *string {
	return s.HealthCheckProtocol
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckCodes(v []*string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckCodes = v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckConnectPort(v int32) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckEnabled(v bool) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckHost(v string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckHost = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckHttpVersion(v string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckHttpVersion = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckInterval(v int32) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckInterval = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckMethod(v string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckMethod = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckPath(v string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckPath = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckProtocol(v string) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckProtocol = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthCheckTimeout(v int32) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthCheckTimeout = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetHealthyThreshold(v int32) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.HealthyThreshold = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) SetUnhealthyThreshold(v int32) *UpdateServerGroupAttributeRequestHealthCheckConfig {
	s.UnhealthyThreshold = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestHealthCheckConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServerGroupAttributeRequestSlowStartConfig struct {
	// The slow start duration.
	//
	// Valid values: **30*	- to **900**.
	//
	// example:
	//
	// 30
	SlowStartDuration *int32 `json:"SlowStartDuration,omitempty" xml:"SlowStartDuration,omitempty"`
	// Specifies whether to enable slow start.
	//
	// - **true**: enables slow start.
	//
	// - **false**: disables slow start.
	//
	// example:
	//
	// false
	SlowStartEnabled *bool `json:"SlowStartEnabled,omitempty" xml:"SlowStartEnabled,omitempty"`
}

func (s UpdateServerGroupAttributeRequestSlowStartConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestSlowStartConfig) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestSlowStartConfig) GetSlowStartDuration() *int32 {
	return s.SlowStartDuration
}

func (s *UpdateServerGroupAttributeRequestSlowStartConfig) GetSlowStartEnabled() *bool {
	return s.SlowStartEnabled
}

func (s *UpdateServerGroupAttributeRequestSlowStartConfig) SetSlowStartDuration(v int32) *UpdateServerGroupAttributeRequestSlowStartConfig {
	s.SlowStartDuration = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestSlowStartConfig) SetSlowStartEnabled(v bool) *UpdateServerGroupAttributeRequestSlowStartConfig {
	s.SlowStartEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestSlowStartConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServerGroupAttributeRequestStickySessionConfig struct {
	// The cookie that is configured on the server.
	//
	// The cookie must be 1 to 200 characters in length, and can contain only ASCII letters and digits. It cannot contain commas (,), semicolons (;), or spaces, and cannot start with a dollar sign ($).
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true*	- and **StickySessionType*	- is set to **Server*	- for the server group.
	//
	// example:
	//
	// B490B5EBF6F3CD402E515D22B******
	Cookie *string `json:"Cookie,omitempty" xml:"Cookie,omitempty"`
	// The timeout period of the cookie. Unit: seconds.
	//
	// Valid values: **1*	- to **86400**.
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true*	- and **StickySessionType*	- is set to **Insert*	- for the server group.
	//
	// example:
	//
	// 1000
	CookieTimeout *int32 `json:"CookieTimeout,omitempty" xml:"CookieTimeout,omitempty"`
	// Specifies whether to enable session persistence. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	StickySessionEnabled *bool `json:"StickySessionEnabled,omitempty" xml:"StickySessionEnabled,omitempty"`
	// The processing method for the Cookie. Valid values:
	//
	// - **Insert**: inserts a Cookie.
	//
	// When a client accesses for the first time, load balancing inserts a Cookie into the returned request (that is, inserts SERVERID into the HTTP or HTTPS response packet). The next time the client accesses with this Cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// - **Server**: rewrites a Cookie.
	//
	// When load balancing detects a user-defined Cookie, it rewrites the original Cookie. The next time the client accesses with the new Cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is **true*	- for the current server group.
	//
	// example:
	//
	// Insert
	StickySessionType *string `json:"StickySessionType,omitempty" xml:"StickySessionType,omitempty"`
}

func (s UpdateServerGroupAttributeRequestStickySessionConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestStickySessionConfig) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) GetCookie() *string {
	return s.Cookie
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) GetCookieTimeout() *int32 {
	return s.CookieTimeout
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) GetStickySessionEnabled() *bool {
	return s.StickySessionEnabled
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) GetStickySessionType() *string {
	return s.StickySessionType
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) SetCookie(v string) *UpdateServerGroupAttributeRequestStickySessionConfig {
	s.Cookie = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) SetCookieTimeout(v int32) *UpdateServerGroupAttributeRequestStickySessionConfig {
	s.CookieTimeout = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) SetStickySessionEnabled(v bool) *UpdateServerGroupAttributeRequestStickySessionConfig {
	s.StickySessionEnabled = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) SetStickySessionType(v string) *UpdateServerGroupAttributeRequestStickySessionConfig {
	s.StickySessionType = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestStickySessionConfig) Validate() error {
	return dara.Validate(s)
}

type UpdateServerGroupAttributeRequestUchConfig struct {
	// The parameter type. Only QueryString is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// QueryString
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The consistent hashing parameter value.
	//
	// This parameter is required.
	//
	// example:
	//
	// abc
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UpdateServerGroupAttributeRequestUchConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateServerGroupAttributeRequestUchConfig) GoString() string {
	return s.String()
}

func (s *UpdateServerGroupAttributeRequestUchConfig) GetType() *string {
	return s.Type
}

func (s *UpdateServerGroupAttributeRequestUchConfig) GetValue() *string {
	return s.Value
}

func (s *UpdateServerGroupAttributeRequestUchConfig) SetType(v string) *UpdateServerGroupAttributeRequestUchConfig {
	s.Type = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestUchConfig) SetValue(v string) *UpdateServerGroupAttributeRequestUchConfig {
	s.Value = &v
	return s
}

func (s *UpdateServerGroupAttributeRequestUchConfig) Validate() error {
	return dara.Validate(s)
}
