// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateServerGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateServerGroupRequest
	GetClientToken() *string
	SetConnectionDrainConfig(v *CreateServerGroupRequestConnectionDrainConfig) *CreateServerGroupRequest
	GetConnectionDrainConfig() *CreateServerGroupRequestConnectionDrainConfig
	SetConnectionSettings(v []*CreateServerGroupRequestConnectionSettings) *CreateServerGroupRequest
	GetConnectionSettings() []*CreateServerGroupRequestConnectionSettings
	SetCrossZoneEnabled(v bool) *CreateServerGroupRequest
	GetCrossZoneEnabled() *bool
	SetDryRun(v bool) *CreateServerGroupRequest
	GetDryRun() *bool
	SetHealthCheckConfig(v *CreateServerGroupRequestHealthCheckConfig) *CreateServerGroupRequest
	GetHealthCheckConfig() *CreateServerGroupRequestHealthCheckConfig
	SetIpVersionAffinityMode(v string) *CreateServerGroupRequest
	GetIpVersionAffinityMode() *string
	SetIpv6Enabled(v bool) *CreateServerGroupRequest
	GetIpv6Enabled() *bool
	SetProtocol(v string) *CreateServerGroupRequest
	GetProtocol() *string
	SetResourceGroupId(v string) *CreateServerGroupRequest
	GetResourceGroupId() *string
	SetScheduler(v string) *CreateServerGroupRequest
	GetScheduler() *string
	SetServerGroupName(v string) *CreateServerGroupRequest
	GetServerGroupName() *string
	SetServerGroupType(v string) *CreateServerGroupRequest
	GetServerGroupType() *string
	SetServiceName(v string) *CreateServerGroupRequest
	GetServiceName() *string
	SetSlowStartConfig(v *CreateServerGroupRequestSlowStartConfig) *CreateServerGroupRequest
	GetSlowStartConfig() *CreateServerGroupRequestSlowStartConfig
	SetStickySessionConfig(v *CreateServerGroupRequestStickySessionConfig) *CreateServerGroupRequest
	GetStickySessionConfig() *CreateServerGroupRequestStickySessionConfig
	SetTag(v []*CreateServerGroupRequestTag) *CreateServerGroupRequest
	GetTag() []*CreateServerGroupRequestTag
	SetUchConfig(v *CreateServerGroupRequestUchConfig) *CreateServerGroupRequest
	GetUchConfig() *CreateServerGroupRequestUchConfig
	SetUpstreamKeepaliveEnabled(v bool) *CreateServerGroupRequest
	GetUpstreamKeepaliveEnabled() *bool
	SetVpcId(v string) *CreateServerGroupRequest
	GetVpcId() *string
}

type CreateServerGroupRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request may be different.
	//
	// example:
	//
	// 5A2CAF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The graceful connection break configuration.
	//
	// After graceful connection break is enabled, load balancing allows existing connections to be transmitted normally within a specified period of time after a backend server is removed or a health check failed.
	//
	// >
	//
	// > - Basic Edition instances do not support graceful connection break. Only Standard Edition and WAF-enhanced Edition instances support this feature.
	//
	// > - Server type and IP type server groups support graceful connection break. Function Compute type server groups do not support this feature.
	ConnectionDrainConfig *CreateServerGroupRequestConnectionDrainConfig `json:"ConnectionDrainConfig,omitempty" xml:"ConnectionDrainConfig,omitempty" type:"Struct"`
	ConnectionSettings    []*CreateServerGroupRequestConnectionSettings  `json:"ConnectionSettings,omitempty" xml:"ConnectionSettings,omitempty" type:"Repeated"`
	// Specifies whether to enable cross-zone load balancing for the server group. Valid values:
	//
	// - **true**: enables cross-zone load balancing (default).
	//
	// - **false**: disables cross-zone load balancing.
	//
	// >
	//
	// > - Basic Edition instances do not support associating with server groups that have cross-zone load balancing disabled. Only Standard Edition and WAF-enhanced Edition instances support this feature.
	//
	// > - Server type and IP type server groups support disabling cross-zone load balancing. Function Compute type server groups do not support this feature.
	//
	// > - Session persistence cannot be enabled when cross-zone load balancing is disabled.
	//
	// example:
	//
	// true
	CrossZoneEnabled *bool `json:"CrossZoneEnabled,omitempty" xml:"CrossZoneEnabled,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: prechecks the request without creating the server group. The system checks whether the required parameters are specified, the request format, and the service limits. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): sends the normal request. After the request passes the precheck, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The health check configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// rg-123
	HealthCheckConfig *CreateServerGroupRequestHealthCheckConfig `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty" type:"Struct"`
	// The IP version affinity mode. Valid values:
	//
	// - NonAffinity: non-affinity mode. This is the default value.
	//
	// - Affinity: affinity mode.
	//
	// This parameter takes effect only when Ipv6Enabled is set to true.
	//
	// example:
	//
	// Affinity
	IpVersionAffinityMode *string `json:"IpVersionAffinityMode,omitempty" xml:"IpVersionAffinityMode,omitempty"`
	// Specifies whether the IP protocol version used by load balancing to forward traffic to the backend server group supports IPv6. Valid values:
	//
	// - **false*	- (default): IPv6 is not supported. The IPv4 type supports adding only IPv4 backend servers.
	//
	// - **true**: the dual-stack type is used. Both IPv4 and IPv6 backend servers can be added.
	//
	// example:
	//
	// true
	Ipv6Enabled *bool `json:"Ipv6Enabled,omitempty" xml:"Ipv6Enabled,omitempty"`
	// The backend protocol. Valid values:
	//
	// - **HTTP*	- (default): supports associating with HTTPS, HTTP, and QUIC listeners.
	//
	// - **HTTPS**: supports associating with HTTP and HTTPS listeners.
	//
	// - **gRPC**: associates with HTTPS listeners.
	//
	// > You do not need to configure the backend protocol when **ServerGroupType*	- is set to **Fc**.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-atstuj3rsop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **Wrr*	- (default): weighted round-robin. Backend servers with higher weights are more likely to be polled.
	//
	// - **Wlc**: weighted least connections. In addition to polling based on the weight of each backend server, this algorithm also considers the actual load (number of connections) of the backend servers. When the weights are the same, backend servers with fewer current connections are more likely to be polled.
	//
	// - **Sch**: consistent hashing. Requests with the same hash factor calculation result are scheduled to the same backend server. If the **UchConfig*	- parameter is not configured, the default hash factor is the source IP address, and requests from the same source IP address are distributed to the same backend server. If the **UchConfig*	- parameter is configured, the hash factor is the URL parameter, and requests with the same URL parameter are distributed to the same backend server.
	//
	//
	// > This parameter takes effect only when **ServerGroupType*	- is set to **Instance*	- or **Ip**.
	//
	// example:
	//
	// Wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The name of the server group. The name must be 2 to 128 characters in length, and must start with a letter, Chinese character, or digit. It can contain digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	ServerGroupName *string `json:"ServerGroupName,omitempty" xml:"ServerGroupName,omitempty"`
	// The type of the server group. Valid values:
	//
	// - **Instance*	- (default): server type. This type of server group supports adding **Ecs**, **Eni**, and **Eci*	- instances.
	//
	// - **Ip**: IP address type. This type of server group supports adding backend servers by IP address.
	//
	// - **Fc**: Function Compute type. This type of server group supports adding Function Compute backend servers.
	//
	// example:
	//
	// Instance
	ServerGroupType *string `json:"ServerGroupType,omitempty" xml:"ServerGroupType,omitempty"`
	// The name of the `K8s Service` that corresponds to the server group. This parameter is applicable only to ALB Ingress scenarios.
	//
	// example:
	//
	// test
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The slow start configuration.
	//
	// After slow start is enabled, newly added backend servers in the server group are warmed up within the specified time period, and the number of requests forwarded to the servers increases linearly.
	//
	// >
	//
	// > - Basic Edition instances do not support slow start. Only Standard Edition and WAF-enhanced Edition instances support this feature.
	//
	// > - Server type and IP backend server groups support slow start. Function Compute backend server groups do not support this feature.
	//
	// > - Slow start can be enabled only when the backend scheduling algorithm is weighted round-robin.
	SlowStartConfig *CreateServerGroupRequestSlowStartConfig `json:"SlowStartConfig,omitempty" xml:"SlowStartConfig,omitempty" type:"Struct"`
	// The session persistence configuration.
	//
	// > This parameter takes effect only when **ServerGroupType*	- is set to **Instance*	- or **Ip**.
	StickySessionConfig *CreateServerGroupRequestStickySessionConfig `json:"StickySessionConfig,omitempty" xml:"StickySessionConfig,omitempty" type:"Struct"`
	// The tags.
	Tag []*CreateServerGroupRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The URL consistent hashing parameter settings.
	UchConfig *CreateServerGroupRequestUchConfig `json:"UchConfig,omitempty" xml:"UchConfig,omitempty" type:"Struct"`
	// Specifies whether to enable backend keep-alive. Valid values:
	//
	// - **true**: enables backend keep-alive.
	//
	// - **false*	- (default): disables backend keep-alive.
	//
	// example:
	//
	// false
	UpstreamKeepaliveEnabled *bool `json:"UpstreamKeepaliveEnabled,omitempty" xml:"UpstreamKeepaliveEnabled,omitempty"`
	// The VPC-connected instance ID. Only servers in this VPC can be added to the server group.
	//
	// > This parameter takes effect only when **ServerGroupType*	- is set to **Instance*	- or **Ip**.
	//
	// example:
	//
	// vpc-bp15zdkdt37pq72zv****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateServerGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateServerGroupRequest) GetConnectionDrainConfig() *CreateServerGroupRequestConnectionDrainConfig {
	return s.ConnectionDrainConfig
}

func (s *CreateServerGroupRequest) GetConnectionSettings() []*CreateServerGroupRequestConnectionSettings {
	return s.ConnectionSettings
}

func (s *CreateServerGroupRequest) GetCrossZoneEnabled() *bool {
	return s.CrossZoneEnabled
}

func (s *CreateServerGroupRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateServerGroupRequest) GetHealthCheckConfig() *CreateServerGroupRequestHealthCheckConfig {
	return s.HealthCheckConfig
}

func (s *CreateServerGroupRequest) GetIpVersionAffinityMode() *string {
	return s.IpVersionAffinityMode
}

func (s *CreateServerGroupRequest) GetIpv6Enabled() *bool {
	return s.Ipv6Enabled
}

func (s *CreateServerGroupRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateServerGroupRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateServerGroupRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *CreateServerGroupRequest) GetServerGroupName() *string {
	return s.ServerGroupName
}

func (s *CreateServerGroupRequest) GetServerGroupType() *string {
	return s.ServerGroupType
}

func (s *CreateServerGroupRequest) GetServiceName() *string {
	return s.ServiceName
}

func (s *CreateServerGroupRequest) GetSlowStartConfig() *CreateServerGroupRequestSlowStartConfig {
	return s.SlowStartConfig
}

func (s *CreateServerGroupRequest) GetStickySessionConfig() *CreateServerGroupRequestStickySessionConfig {
	return s.StickySessionConfig
}

func (s *CreateServerGroupRequest) GetTag() []*CreateServerGroupRequestTag {
	return s.Tag
}

func (s *CreateServerGroupRequest) GetUchConfig() *CreateServerGroupRequestUchConfig {
	return s.UchConfig
}

func (s *CreateServerGroupRequest) GetUpstreamKeepaliveEnabled() *bool {
	return s.UpstreamKeepaliveEnabled
}

func (s *CreateServerGroupRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateServerGroupRequest) SetClientToken(v string) *CreateServerGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateServerGroupRequest) SetConnectionDrainConfig(v *CreateServerGroupRequestConnectionDrainConfig) *CreateServerGroupRequest {
	s.ConnectionDrainConfig = v
	return s
}

func (s *CreateServerGroupRequest) SetConnectionSettings(v []*CreateServerGroupRequestConnectionSettings) *CreateServerGroupRequest {
	s.ConnectionSettings = v
	return s
}

func (s *CreateServerGroupRequest) SetCrossZoneEnabled(v bool) *CreateServerGroupRequest {
	s.CrossZoneEnabled = &v
	return s
}

func (s *CreateServerGroupRequest) SetDryRun(v bool) *CreateServerGroupRequest {
	s.DryRun = &v
	return s
}

func (s *CreateServerGroupRequest) SetHealthCheckConfig(v *CreateServerGroupRequestHealthCheckConfig) *CreateServerGroupRequest {
	s.HealthCheckConfig = v
	return s
}

func (s *CreateServerGroupRequest) SetIpVersionAffinityMode(v string) *CreateServerGroupRequest {
	s.IpVersionAffinityMode = &v
	return s
}

func (s *CreateServerGroupRequest) SetIpv6Enabled(v bool) *CreateServerGroupRequest {
	s.Ipv6Enabled = &v
	return s
}

func (s *CreateServerGroupRequest) SetProtocol(v string) *CreateServerGroupRequest {
	s.Protocol = &v
	return s
}

func (s *CreateServerGroupRequest) SetResourceGroupId(v string) *CreateServerGroupRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateServerGroupRequest) SetScheduler(v string) *CreateServerGroupRequest {
	s.Scheduler = &v
	return s
}

func (s *CreateServerGroupRequest) SetServerGroupName(v string) *CreateServerGroupRequest {
	s.ServerGroupName = &v
	return s
}

func (s *CreateServerGroupRequest) SetServerGroupType(v string) *CreateServerGroupRequest {
	s.ServerGroupType = &v
	return s
}

func (s *CreateServerGroupRequest) SetServiceName(v string) *CreateServerGroupRequest {
	s.ServiceName = &v
	return s
}

func (s *CreateServerGroupRequest) SetSlowStartConfig(v *CreateServerGroupRequestSlowStartConfig) *CreateServerGroupRequest {
	s.SlowStartConfig = v
	return s
}

func (s *CreateServerGroupRequest) SetStickySessionConfig(v *CreateServerGroupRequestStickySessionConfig) *CreateServerGroupRequest {
	s.StickySessionConfig = v
	return s
}

func (s *CreateServerGroupRequest) SetTag(v []*CreateServerGroupRequestTag) *CreateServerGroupRequest {
	s.Tag = v
	return s
}

func (s *CreateServerGroupRequest) SetUchConfig(v *CreateServerGroupRequestUchConfig) *CreateServerGroupRequest {
	s.UchConfig = v
	return s
}

func (s *CreateServerGroupRequest) SetUpstreamKeepaliveEnabled(v bool) *CreateServerGroupRequest {
	s.UpstreamKeepaliveEnabled = &v
	return s
}

func (s *CreateServerGroupRequest) SetVpcId(v string) *CreateServerGroupRequest {
	s.VpcId = &v
	return s
}

func (s *CreateServerGroupRequest) Validate() error {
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
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UchConfig != nil {
		if err := s.UchConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateServerGroupRequestConnectionDrainConfig struct {
	// Specifies whether to enable connection draining. Valid values:
	//
	// - **true**: enables connection draining.
	//
	// - **false**: disables connection draining (default).
	//
	// example:
	//
	// false
	ConnectionDrainEnabled *bool `json:"ConnectionDrainEnabled,omitempty" xml:"ConnectionDrainEnabled,omitempty"`
	// The connection draining timeout period.
	//
	// Valid values: **0*	- to **900**.
	//
	// Default value: **300**.
	//
	// example:
	//
	// 300
	ConnectionDrainTimeout *int32 `json:"ConnectionDrainTimeout,omitempty" xml:"ConnectionDrainTimeout,omitempty"`
}

func (s CreateServerGroupRequestConnectionDrainConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestConnectionDrainConfig) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestConnectionDrainConfig) GetConnectionDrainEnabled() *bool {
	return s.ConnectionDrainEnabled
}

func (s *CreateServerGroupRequestConnectionDrainConfig) GetConnectionDrainTimeout() *int32 {
	return s.ConnectionDrainTimeout
}

func (s *CreateServerGroupRequestConnectionDrainConfig) SetConnectionDrainEnabled(v bool) *CreateServerGroupRequestConnectionDrainConfig {
	s.ConnectionDrainEnabled = &v
	return s
}

func (s *CreateServerGroupRequestConnectionDrainConfig) SetConnectionDrainTimeout(v int32) *CreateServerGroupRequestConnectionDrainConfig {
	s.ConnectionDrainTimeout = &v
	return s
}

func (s *CreateServerGroupRequestConnectionDrainConfig) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestConnectionSettings struct {
	// example:
	//
	// RequestTimeout
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// example:
	//
	// 600
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateServerGroupRequestConnectionSettings) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestConnectionSettings) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestConnectionSettings) GetKey() *string {
	return s.Key
}

func (s *CreateServerGroupRequestConnectionSettings) GetValue() *string {
	return s.Value
}

func (s *CreateServerGroupRequestConnectionSettings) SetKey(v string) *CreateServerGroupRequestConnectionSettings {
	s.Key = &v
	return s
}

func (s *CreateServerGroupRequestConnectionSettings) SetValue(v string) *CreateServerGroupRequestConnectionSettings {
	s.Value = &v
	return s
}

func (s *CreateServerGroupRequestConnectionSettings) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestHealthCheckConfig struct {
	// The list of status codes that indicate a successful health check.
	HealthCheckCodes []*string `json:"HealthCheckCodes,omitempty" xml:"HealthCheckCodes,omitempty" type:"Repeated"`
	// The port of the backend server used for health checks.
	//
	// Valid values: **0*	- to **65535**.
	//
	// Default value: **0**, which indicates that the port of the backend server is used for health checks.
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
	// > By default, health checks are enabled when **ServerGroupType*	- is set to **Instance*	- or **Ip**, and disabled when **ServerGroupType*	- is set to **Fc**.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	HealthCheckEnabled *bool `json:"HealthCheckEnabled,omitempty" xml:"HealthCheckEnabled,omitempty"`
	// The domain name used for health checks. Valid values:
	//
	// - **Internal IP address of the backend server*	- (default): uses the internal IP address of the backend server as the domain name for health checks.
	//
	// - **Custom domain name**: specifies a domain name.
	//
	//   - The domain name must be 1 to 80 characters in length.
	//
	//   - It can contain lowercase letters, digits, hyphens (-), and periods (.).
	//
	//   - It must contain at least one period (.), and the period (.) cannot be at the beginning or end.
	//
	//   - The rightmost domain label can contain only letters, and cannot contain digits or hyphens (-).
	//
	//   - The hyphen (-) cannot be at the beginning or end.
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// www.example.com
	HealthCheckHost *string `json:"HealthCheckHost,omitempty" xml:"HealthCheckHost,omitempty"`
	// The HTTP version used for health checks. Valid values: **HTTP1.0*	- and **HTTP1.1*	- (default).
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// HTTP1.1
	HealthCheckHttpVersion *string `json:"HealthCheckHttpVersion,omitempty" xml:"HealthCheckHttpVersion,omitempty"`
	// The interval between two consecutive health checks. Unit: seconds.
	//
	// Valid values: **1*	- to **50**.
	//
	// Default value: **2**.
	//
	// example:
	//
	// 2
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The HTTP method used for health checks. Valid values:
	//
	// - **GET**: if the length of the response message exceeds 8 KB, it is truncated, but this does not affect the health check result.
	//
	// - **POST**: the default method for gRPC listener health checks.
	//
	// - **HEAD*	- (default): the default method for HTTP and HTTPS listener health checks.
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// HEAD
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The path used for health checks.
	//
	// The path must be 1 to 80 characters in length, and can contain only letters, digits, and the following special characters: `-/.%?#&=` and extended characters `_;~!()*[]@$^:\",+`. The URL must start with a forward slash (/).
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// /test/index.html
	HealthCheckPath *string `json:"HealthCheckPath,omitempty" xml:"HealthCheckPath,omitempty"`
	// The protocol used for health checks. Valid values:
	//
	// - **HTTP**: sends HEAD or GET requests to perform impersonation of browser access and check whether the server application is healthy.
	//
	// - **HTTPS**: sends HEAD or GET requests to perform impersonation of browser access and check whether the server application is healthy (data encryption, which makes it more secure than HTTP).
	//
	// - **TCP**: sends SYN handshake messages to check whether the server port is alive.
	//
	// - **gRPC**: sends POST or GET requests to check whether the server application is healthy.
	//
	// example:
	//
	// HTTP
	HealthCheckProtocol *string `json:"HealthCheckProtocol,omitempty" xml:"HealthCheckProtocol,omitempty"`
	// The timeout period for a health check response. If the backend server does not respond within the specified timeout period, the health check fails. Unit: seconds.
	//
	// Valid values: **1*	- to **300**.
	//
	// Default value: **5**.
	//
	// example:
	//
	// 5
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The number of consecutive successful health checks required to change the health check status of a backend server from **Failed*	- to **Successful**.
	//
	// Valid values: **2*	- to **10**.
	//
	// Default value: **3**.
	//
	// example:
	//
	// 3
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The number of consecutive failed health checks required to change the health check status of a backend server from **Successful*	- to **Failed**.
	//
	// Valid values: **2*	- to **10**.
	//
	// Default value: **3**.
	//
	// example:
	//
	// 3
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s CreateServerGroupRequestHealthCheckConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestHealthCheckConfig) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckCodes() []*string {
	return s.HealthCheckCodes
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckEnabled() *bool {
	return s.HealthCheckEnabled
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckHost() *string {
	return s.HealthCheckHost
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckHttpVersion() *string {
	return s.HealthCheckHttpVersion
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckPath() *string {
	return s.HealthCheckPath
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckProtocol() *string {
	return s.HealthCheckProtocol
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *CreateServerGroupRequestHealthCheckConfig) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckCodes(v []*string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckCodes = v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckConnectPort(v int32) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckEnabled(v bool) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckEnabled = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckHost(v string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckHost = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckHttpVersion(v string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckHttpVersion = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckInterval(v int32) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckInterval = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckMethod(v string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckMethod = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckPath(v string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckPath = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckProtocol(v string) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckProtocol = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthCheckTimeout(v int32) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthCheckTimeout = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetHealthyThreshold(v int32) *CreateServerGroupRequestHealthCheckConfig {
	s.HealthyThreshold = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) SetUnhealthyThreshold(v int32) *CreateServerGroupRequestHealthCheckConfig {
	s.UnhealthyThreshold = &v
	return s
}

func (s *CreateServerGroupRequestHealthCheckConfig) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestSlowStartConfig struct {
	// The slow start duration.
	//
	// Valid values: **30*	- to **900**.
	//
	// Default value: **30**.
	//
	// example:
	//
	// 30
	SlowStartDuration *int32 `json:"SlowStartDuration,omitempty" xml:"SlowStartDuration,omitempty"`
	// Specifies whether to enable slow start. Valid values:
	//
	// - **true**: enables slow start.
	//
	// - **false**: disables slow start (default).
	//
	// example:
	//
	// false
	SlowStartEnabled *bool `json:"SlowStartEnabled,omitempty" xml:"SlowStartEnabled,omitempty"`
}

func (s CreateServerGroupRequestSlowStartConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestSlowStartConfig) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestSlowStartConfig) GetSlowStartDuration() *int32 {
	return s.SlowStartDuration
}

func (s *CreateServerGroupRequestSlowStartConfig) GetSlowStartEnabled() *bool {
	return s.SlowStartEnabled
}

func (s *CreateServerGroupRequestSlowStartConfig) SetSlowStartDuration(v int32) *CreateServerGroupRequestSlowStartConfig {
	s.SlowStartDuration = &v
	return s
}

func (s *CreateServerGroupRequestSlowStartConfig) SetSlowStartEnabled(v bool) *CreateServerGroupRequestSlowStartConfig {
	s.SlowStartEnabled = &v
	return s
}

func (s *CreateServerGroupRequestSlowStartConfig) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestStickySessionConfig struct {
	// The cookie configured on the server.
	//
	// The cookie must be 1 to 200 characters in length, and can contain only ASCII letters and digits. It cannot contain commas (,), semicolons (;), or spaces, and cannot start with a dollar sign ($).
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true*	- and **StickySessionType*	- is set to **server**.
	//
	// example:
	//
	// B490B6EBF6F3CD402E515D22BCDA****
	Cookie *string `json:"Cookie,omitempty" xml:"Cookie,omitempty"`
	// The timeout period of the cookie. Unit: seconds.
	//
	// Valid values: **1*	- to **86400**.
	//
	// Default value: **1000**.
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true*	- and **StickySessionType*	- is set to **Insert**.
	//
	// example:
	//
	// 1000
	CookieTimeout *int32 `json:"CookieTimeout,omitempty" xml:"CookieTimeout,omitempty"`
	// Specifies whether to enable session persistence. Valid values:
	//
	// - **true**: enables session persistence.
	//
	// - **false**: disables session persistence.
	//
	// > This parameter takes effect only when **ServerGroupType*	- is set to **Instance*	- or **Ip**.
	//
	// example:
	//
	// false
	StickySessionEnabled *bool `json:"StickySessionEnabled,omitempty" xml:"StickySessionEnabled,omitempty"`
	// The method used to handle cookies. Valid values:
	//
	// - **Insert*	- (default): inserts a cookie.
	//
	// When a client accesses the server for the first time, load balancing inserts a cookie (that is, inserts SERVERID into the HTTP or HTTPS response message). The next time the client accesses the server with this cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// - **Server**: rewrites a cookie.
	//
	// When load balancing detects a user-defined cookie, it rewrites the original cookie. The next time the client accesses the server with the new cookie, load balancing forwards the request to the previously recorded backend server.
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true**.
	//
	// example:
	//
	// Insert
	StickySessionType *string `json:"StickySessionType,omitempty" xml:"StickySessionType,omitempty"`
}

func (s CreateServerGroupRequestStickySessionConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestStickySessionConfig) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestStickySessionConfig) GetCookie() *string {
	return s.Cookie
}

func (s *CreateServerGroupRequestStickySessionConfig) GetCookieTimeout() *int32 {
	return s.CookieTimeout
}

func (s *CreateServerGroupRequestStickySessionConfig) GetStickySessionEnabled() *bool {
	return s.StickySessionEnabled
}

func (s *CreateServerGroupRequestStickySessionConfig) GetStickySessionType() *string {
	return s.StickySessionType
}

func (s *CreateServerGroupRequestStickySessionConfig) SetCookie(v string) *CreateServerGroupRequestStickySessionConfig {
	s.Cookie = &v
	return s
}

func (s *CreateServerGroupRequestStickySessionConfig) SetCookieTimeout(v int32) *CreateServerGroupRequestStickySessionConfig {
	s.CookieTimeout = &v
	return s
}

func (s *CreateServerGroupRequestStickySessionConfig) SetStickySessionEnabled(v bool) *CreateServerGroupRequestStickySessionConfig {
	s.StickySessionEnabled = &v
	return s
}

func (s *CreateServerGroupRequestStickySessionConfig) SetStickySessionType(v string) *CreateServerGroupRequestStickySessionConfig {
	s.StickySessionType = &v
	return s
}

func (s *CreateServerGroupRequestStickySessionConfig) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestTag struct {
	// The tag key. The key can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`, or contain `http://` or `https://`.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The value can be up to 128 characters in length, and cannot start with `aliyun` or `acs:`, or contain `http://` or `https://`.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateServerGroupRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestTag) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateServerGroupRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateServerGroupRequestTag) SetKey(v string) *CreateServerGroupRequestTag {
	s.Key = &v
	return s
}

func (s *CreateServerGroupRequestTag) SetValue(v string) *CreateServerGroupRequestTag {
	s.Value = &v
	return s
}

func (s *CreateServerGroupRequestTag) Validate() error {
	return dara.Validate(s)
}

type CreateServerGroupRequestUchConfig struct {
	// The parameter type. Set the value to **QueryString**.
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

func (s CreateServerGroupRequestUchConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateServerGroupRequestUchConfig) GoString() string {
	return s.String()
}

func (s *CreateServerGroupRequestUchConfig) GetType() *string {
	return s.Type
}

func (s *CreateServerGroupRequestUchConfig) GetValue() *string {
	return s.Value
}

func (s *CreateServerGroupRequestUchConfig) SetType(v string) *CreateServerGroupRequestUchConfig {
	s.Type = &v
	return s
}

func (s *CreateServerGroupRequestUchConfig) SetValue(v string) *CreateServerGroupRequestUchConfig {
	s.Value = &v
	return s
}

func (s *CreateServerGroupRequestUchConfig) Validate() error {
	return dara.Validate(s)
}
