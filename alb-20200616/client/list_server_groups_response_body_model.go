// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListServerGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListServerGroupsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListServerGroupsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListServerGroupsResponseBody
	GetRequestId() *string
	SetServerGroups(v []*ListServerGroupsResponseBodyServerGroups) *ListServerGroupsResponseBody
	GetServerGroups() []*ListServerGroupsResponseBodyServerGroups
	SetTotalCount(v int32) *ListServerGroupsResponseBody
	GetTotalCount() *int32
}

type ListServerGroupsResponseBody struct {
	// The number of entries returned per request in a paginated query.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to retrieve the next page of results. Valid values:
	//
	// - If **NextToken*	- is empty, no more results are available.
	//
	// - If **NextToken*	- is returned, the value is the token for the next query.
	//
	// example:
	//
	// caeba0bbb2be03f8****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CEF72CEB-54B6-4AE8-B225-F876******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of backend server groups.
	ServerGroups []*ListServerGroupsResponseBodyServerGroups `json:"ServerGroups,omitempty" xml:"ServerGroups,omitempty" type:"Repeated"`
	// The total number of entries.
	//
	// example:
	//
	// 1000
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListServerGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListServerGroupsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListServerGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListServerGroupsResponseBody) GetServerGroups() []*ListServerGroupsResponseBodyServerGroups {
	return s.ServerGroups
}

func (s *ListServerGroupsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListServerGroupsResponseBody) SetMaxResults(v int32) *ListServerGroupsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListServerGroupsResponseBody) SetNextToken(v string) *ListServerGroupsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListServerGroupsResponseBody) SetRequestId(v string) *ListServerGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListServerGroupsResponseBody) SetServerGroups(v []*ListServerGroupsResponseBodyServerGroups) *ListServerGroupsResponseBody {
	s.ServerGroups = v
	return s
}

func (s *ListServerGroupsResponseBody) SetTotalCount(v int32) *ListServerGroupsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListServerGroupsResponseBody) Validate() error {
	if s.ServerGroups != nil {
		for _, item := range s.ServerGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListServerGroupsResponseBodyServerGroups struct {
	// Indicates whether configuration management is enabled. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	ConfigManagedEnabled *bool `json:"ConfigManagedEnabled,omitempty" xml:"ConfigManagedEnabled,omitempty"`
	// The graceful connection break configuration.
	//
	// When graceful connection break is enabled, load balancing allows existing connections to be transmitted normally within a specified period after a backend server is removed or a health check failed.
	//
	// >
	//
	// > - Graceful connection break is not supported by Basic Edition instances. Only Standard Edition and WAF Enhanced Edition instances support this feature.
	//
	// > - Graceful connection break is supported by server groups of the server type and IP type, but not by server groups of the Function Compute type.
	ConnectionDrainConfig *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig `json:"ConnectionDrainConfig,omitempty" xml:"ConnectionDrainConfig,omitempty" type:"Struct"`
	ConnectionSettings    []*ListServerGroupsResponseBodyServerGroupsConnectionSettings  `json:"ConnectionSettings,omitempty" xml:"ConnectionSettings,omitempty" type:"Repeated"`
	// The time when the resource was created. The time is displayed in UTC and follows the ISO 8601 standard in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 2022-07-02T02:49:05Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// Specifies whether to enable cross-zone load balancing for the server group. Valid values:
	//
	// - **true**: Enabled. This is the default value.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	CrossZoneEnabled *bool `json:"CrossZoneEnabled,omitempty" xml:"CrossZoneEnabled,omitempty"`
	// The health check configuration.
	HealthCheckConfig *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty" type:"Struct"`
	// The IP version affinity mode. Valid values:
	//
	// - NonAffinity: No affinity mode. This is the default value.
	//
	// - Affinity: Affinity mode.
	//
	// This parameter takes effect only when Ipv6Enabled is set to true.
	//
	// example:
	//
	// Affinity
	IpVersionAffinityMode *string `json:"IpVersionAffinityMode,omitempty" xml:"IpVersionAffinityMode,omitempty"`
	// Indicates whether the IP protocol version used by the load balancing to forward traffic to the backend server group supports IPv6. Valid values:
	//
	// - **false*	- (default): IPv6 is not supported. For the IPv4 type, only IPv4 backend servers can be added.
	//
	// - **true**: Dual-stack type. Both IPv4 and IPv6 backend servers can be added.
	//
	// example:
	//
	// false
	Ipv6Enabled *bool `json:"Ipv6Enabled,omitempty" xml:"Ipv6Enabled,omitempty"`
	// The backend protocol type. Valid values:
	//
	// - **HTTP**: Supports association with HTTPS, HTTP, and QUIC listeners.
	//
	// - **HTTPS**: Supports association with HTTPS listeners.
	//
	// - **GRPC**: Supports association with HTTPS and QUIC listeners.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The IDs of the associated instances.
	RelatedLoadBalancerIds []*string `json:"RelatedLoadBalancerIds,omitempty" xml:"RelatedLoadBalancerIds,omitempty" type:"Repeated"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-atstuj3rtop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The scheduling algorithm. Valid values:
	//
	// - **Wrr**: Weighted round-robin. Backend servers with higher weights are more likely to be polled.
	//
	// - **Wlc**: Weighted least connections. In addition to the weight of each backend server, the actual load (number of connections) is also considered. When weights are the same, backend servers with fewer current connections are more likely to be polled.
	//
	// - **Sch**: Consistent hashing. Requests with the same hash factor calculation result are scheduled to the same backend server. If the UchConfig parameter is not configured, the default hash factor is the source IP address, and requests from the same source IP address are distributed to the same backend server. If the UchConfig parameter is configured, the hash factor is the URL parameter, and requests with the same URL parameter are distributed to the same backend server.
	//
	// example:
	//
	// Wrr
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
	// The number of servers in the server group.
	//
	// example:
	//
	// 1
	ServerCount *int32 `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	// The ID of the server group.
	//
	// example:
	//
	// sgp-cige6j****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The name of the server group.
	//
	// example:
	//
	// Group3
	ServerGroupName *string `json:"ServerGroupName,omitempty" xml:"ServerGroupName,omitempty"`
	// The status of the server group. Valid values:
	//
	// - **Creating**: The server group is being created.
	//
	// - **Available**: The server group is available.
	//
	// - **Configuring**: The server group is being reconfigured.
	//
	// example:
	//
	// Available
	ServerGroupStatus *string `json:"ServerGroupStatus,omitempty" xml:"ServerGroupStatus,omitempty"`
	// The type of the server group. Valid values:
	//
	// - **Instance**: Server type, including ECS, ENI, and ECI instances.
	//
	// - **Ip**: IP address type.
	//
	// - **Fc**: Function Compute type.
	//
	// example:
	//
	// Instance
	ServerGroupType *string `json:"ServerGroupType,omitempty" xml:"ServerGroupType,omitempty"`
	// The service name.
	//
	// example:
	//
	// test
	ServiceName *string `json:"ServiceName,omitempty" xml:"ServiceName,omitempty"`
	// The slow start configuration.
	//
	// After slow start is enabled, newly added backend servers in the backend server group are warmed up within a specified period, and the number of requests forwarded to the servers increases linearly.
	//
	// >
	//
	// > - Slow start is not supported by Basic Edition instances. Only Standard Edition and WAF Enhanced Edition instances support this feature.
	//
	// > - Slow start can be configured for server groups of the server type and IP type, but not for server groups of the Function Compute type.
	//
	// > - Slow start can be enabled only when the backend scheduling algorithm is set to the weighted polling algorithm.
	SlowStartConfig *ListServerGroupsResponseBodyServerGroupsSlowStartConfig `json:"SlowStartConfig,omitempty" xml:"SlowStartConfig,omitempty" type:"Struct"`
	// The session persistence configuration.
	StickySessionConfig *ListServerGroupsResponseBodyServerGroupsStickySessionConfig `json:"StickySessionConfig,omitempty" xml:"StickySessionConfig,omitempty" type:"Struct"`
	// The list of tags bound to the server group.
	Tags []*ListServerGroupsResponseBodyServerGroupsTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The URL consistent hash parameter settings.
	UchConfig *ListServerGroupsResponseBodyServerGroupsUchConfig `json:"UchConfig,omitempty" xml:"UchConfig,omitempty" type:"Struct"`
	// Indicates whether upstream keep-alive is enabled. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	UpstreamKeepaliveEnabled *bool `json:"UpstreamKeepaliveEnabled,omitempty" xml:"UpstreamKeepaliveEnabled,omitempty"`
	// The VPC-connected instance ID.
	//
	// example:
	//
	// vpc-bp15zckdt37pq72zv****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroups) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroups) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroups) GetConfigManagedEnabled() *bool {
	return s.ConfigManagedEnabled
}

func (s *ListServerGroupsResponseBodyServerGroups) GetConnectionDrainConfig() *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig {
	return s.ConnectionDrainConfig
}

func (s *ListServerGroupsResponseBodyServerGroups) GetConnectionSettings() []*ListServerGroupsResponseBodyServerGroupsConnectionSettings {
	return s.ConnectionSettings
}

func (s *ListServerGroupsResponseBodyServerGroups) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListServerGroupsResponseBodyServerGroups) GetCrossZoneEnabled() *bool {
	return s.CrossZoneEnabled
}

func (s *ListServerGroupsResponseBodyServerGroups) GetHealthCheckConfig() *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	return s.HealthCheckConfig
}

func (s *ListServerGroupsResponseBodyServerGroups) GetIpVersionAffinityMode() *string {
	return s.IpVersionAffinityMode
}

func (s *ListServerGroupsResponseBodyServerGroups) GetIpv6Enabled() *bool {
	return s.Ipv6Enabled
}

func (s *ListServerGroupsResponseBodyServerGroups) GetProtocol() *string {
	return s.Protocol
}

func (s *ListServerGroupsResponseBodyServerGroups) GetRelatedLoadBalancerIds() []*string {
	return s.RelatedLoadBalancerIds
}

func (s *ListServerGroupsResponseBodyServerGroups) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListServerGroupsResponseBodyServerGroups) GetScheduler() *string {
	return s.Scheduler
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServerCount() *int32 {
	return s.ServerCount
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServerGroupName() *string {
	return s.ServerGroupName
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServerGroupStatus() *string {
	return s.ServerGroupStatus
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServerGroupType() *string {
	return s.ServerGroupType
}

func (s *ListServerGroupsResponseBodyServerGroups) GetServiceName() *string {
	return s.ServiceName
}

func (s *ListServerGroupsResponseBodyServerGroups) GetSlowStartConfig() *ListServerGroupsResponseBodyServerGroupsSlowStartConfig {
	return s.SlowStartConfig
}

func (s *ListServerGroupsResponseBodyServerGroups) GetStickySessionConfig() *ListServerGroupsResponseBodyServerGroupsStickySessionConfig {
	return s.StickySessionConfig
}

func (s *ListServerGroupsResponseBodyServerGroups) GetTags() []*ListServerGroupsResponseBodyServerGroupsTags {
	return s.Tags
}

func (s *ListServerGroupsResponseBodyServerGroups) GetUchConfig() *ListServerGroupsResponseBodyServerGroupsUchConfig {
	return s.UchConfig
}

func (s *ListServerGroupsResponseBodyServerGroups) GetUpstreamKeepaliveEnabled() *bool {
	return s.UpstreamKeepaliveEnabled
}

func (s *ListServerGroupsResponseBodyServerGroups) GetVpcId() *string {
	return s.VpcId
}

func (s *ListServerGroupsResponseBodyServerGroups) SetConfigManagedEnabled(v bool) *ListServerGroupsResponseBodyServerGroups {
	s.ConfigManagedEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetConnectionDrainConfig(v *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) *ListServerGroupsResponseBodyServerGroups {
	s.ConnectionDrainConfig = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetConnectionSettings(v []*ListServerGroupsResponseBodyServerGroupsConnectionSettings) *ListServerGroupsResponseBodyServerGroups {
	s.ConnectionSettings = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetCreateTime(v string) *ListServerGroupsResponseBodyServerGroups {
	s.CreateTime = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetCrossZoneEnabled(v bool) *ListServerGroupsResponseBodyServerGroups {
	s.CrossZoneEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetHealthCheckConfig(v *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) *ListServerGroupsResponseBodyServerGroups {
	s.HealthCheckConfig = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetIpVersionAffinityMode(v string) *ListServerGroupsResponseBodyServerGroups {
	s.IpVersionAffinityMode = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetIpv6Enabled(v bool) *ListServerGroupsResponseBodyServerGroups {
	s.Ipv6Enabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetProtocol(v string) *ListServerGroupsResponseBodyServerGroups {
	s.Protocol = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetRelatedLoadBalancerIds(v []*string) *ListServerGroupsResponseBodyServerGroups {
	s.RelatedLoadBalancerIds = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetResourceGroupId(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ResourceGroupId = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetScheduler(v string) *ListServerGroupsResponseBodyServerGroups {
	s.Scheduler = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServerCount(v int32) *ListServerGroupsResponseBodyServerGroups {
	s.ServerCount = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServerGroupId(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ServerGroupId = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServerGroupName(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ServerGroupName = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServerGroupStatus(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ServerGroupStatus = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServerGroupType(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ServerGroupType = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetServiceName(v string) *ListServerGroupsResponseBodyServerGroups {
	s.ServiceName = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetSlowStartConfig(v *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) *ListServerGroupsResponseBodyServerGroups {
	s.SlowStartConfig = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetStickySessionConfig(v *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) *ListServerGroupsResponseBodyServerGroups {
	s.StickySessionConfig = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetTags(v []*ListServerGroupsResponseBodyServerGroupsTags) *ListServerGroupsResponseBodyServerGroups {
	s.Tags = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetUchConfig(v *ListServerGroupsResponseBodyServerGroupsUchConfig) *ListServerGroupsResponseBodyServerGroups {
	s.UchConfig = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetUpstreamKeepaliveEnabled(v bool) *ListServerGroupsResponseBodyServerGroups {
	s.UpstreamKeepaliveEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) SetVpcId(v string) *ListServerGroupsResponseBodyServerGroups {
	s.VpcId = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroups) Validate() error {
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
	if s.Tags != nil {
		for _, item := range s.Tags {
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

type ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig struct {
	// Specifies whether to enable connection draining.
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	ConnectionDrainEnabled *bool `json:"ConnectionDrainEnabled,omitempty" xml:"ConnectionDrainEnabled,omitempty"`
	// The timeout period for connection draining.
	//
	// example:
	//
	// 300
	ConnectionDrainTimeout *int32 `json:"ConnectionDrainTimeout,omitempty" xml:"ConnectionDrainTimeout,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) GetConnectionDrainEnabled() *bool {
	return s.ConnectionDrainEnabled
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) GetConnectionDrainTimeout() *int32 {
	return s.ConnectionDrainTimeout
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) SetConnectionDrainEnabled(v bool) *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig {
	s.ConnectionDrainEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) SetConnectionDrainTimeout(v int32) *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig {
	s.ConnectionDrainTimeout = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionDrainConfig) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsConnectionSettings struct {
	// example:
	//
	// RequestTimeout
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// example:
	//
	// 600
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsConnectionSettings) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsConnectionSettings) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionSettings) GetKey() *string {
	return s.Key
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionSettings) GetValue() *string {
	return s.Value
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionSettings) SetKey(v string) *ListServerGroupsResponseBodyServerGroupsConnectionSettings {
	s.Key = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionSettings) SetValue(v string) *ListServerGroupsResponseBodyServerGroupsConnectionSettings {
	s.Value = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsConnectionSettings) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsHealthCheckConfig struct {
	// The list of status codes that indicate a successful health check.
	HealthCheckCodes []*string `json:"HealthCheckCodes,omitempty" xml:"HealthCheckCodes,omitempty" type:"Repeated"`
	// The port of the backend server used for health checks. Valid values: **0*	- to **65535**. A value of **0*	- indicates that the port of the backend server is used for health checks.
	//
	// example:
	//
	// 80
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// Indicates whether health checks are enabled. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	HealthCheckEnabled *bool `json:"HealthCheckEnabled,omitempty" xml:"HealthCheckEnabled,omitempty"`
	// The domain name used for health checks.
	//
	// - **Use the internal IP address of the backend server*	- (default): The internal IP address of the backend server is used as the domain name for health checks.
	//
	// - **Specify a domain name**: Enter a domain name.
	//
	//   - The domain name must be 1 to 80 characters in length.
	//
	//   - It can contain lowercase letters, digits, hyphens (-), and periods (.).
	//
	//   - It must contain at least one period (.), and the period (.) cannot be at the beginning or end.
	//
	//   - The rightmost domain label can contain only letters, and cannot contain digits or hyphens (-).
	//
	//   - A hyphen (-) cannot be at the beginning or end.
	//
	// >
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// www.example.com
	HealthCheckHost *string `json:"HealthCheckHost,omitempty" xml:"HealthCheckHost,omitempty"`
	// The HTTP version for health checks. Valid values: **HTTP1.0*	- and **HTTP1.1**.
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// HTTP1.1
	HealthCheckHttpVersion *string `json:"HealthCheckHttpVersion,omitempty" xml:"HealthCheckHttpVersion,omitempty"`
	// The interval between two consecutive health checks. Unit: seconds. Valid values: **1*	- to **50**.
	//
	// example:
	//
	// 5
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The HTTP method used for health checks. Valid values:
	//
	// - **GET**: If the response message exceeds 8 KB, it is truncated. However, this does not affect the health check result.
	//
	// - **POST**: The POST method is used by default for gRPC listener health checks.
	//
	// - **HEAD**: The HEAD method is used by default for HTTP and HTTPS listener health checks.
	//
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// HEAD
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The path used for health checks.
	//
	// > This parameter takes effect only when **HealthCheckProtocol*	- is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// /test/index.html
	HealthCheckPath *string `json:"HealthCheckPath,omitempty" xml:"HealthCheckPath,omitempty"`
	// The protocol used for health checks. Valid values:
	//
	// - **HTTP**: Sends HEAD or GET requests for browser impersonation to check whether the server application is healthy.
	//
	// - **HTTPS**: Sends HEAD or GET requests for browser impersonation to check whether the server application is healthy. (Data encryption, more secure than HTTP.)
	//
	// - **TCP**: Sends SYN handshake messages to check whether the server port is alive.
	//
	// - **gRPC**: Sends POST or GET requests to check whether the server application is healthy.
	//
	// example:
	//
	// HTTP
	HealthCheckProtocol *string `json:"HealthCheckProtocol,omitempty" xml:"HealthCheckProtocol,omitempty"`
	// The timeout period for a health check response. If the backend server does not respond within the specified timeout period, the health check fails. Unit: seconds.
	//
	// example:
	//
	// 3
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The number of consecutive successful health checks required to change the health check status of a backend server from **Failed*	- to **Successful**.
	//
	// example:
	//
	// 4
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The number of consecutive failed health checks required to change the health check status of a backend server from **Successful*	- to **Failed**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckCodes() []*string {
	return s.HealthCheckCodes
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckEnabled() *bool {
	return s.HealthCheckEnabled
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckHost() *string {
	return s.HealthCheckHost
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckHttpVersion() *string {
	return s.HealthCheckHttpVersion
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckPath() *string {
	return s.HealthCheckPath
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckProtocol() *string {
	return s.HealthCheckProtocol
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckCodes(v []*string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckCodes = v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckConnectPort(v int32) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckEnabled(v bool) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckHost(v string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckHost = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckHttpVersion(v string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckHttpVersion = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckInterval(v int32) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckInterval = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckMethod(v string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckMethod = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckPath(v string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckPath = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckProtocol(v string) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckProtocol = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthCheckTimeout(v int32) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthCheckTimeout = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetHealthyThreshold(v int32) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.HealthyThreshold = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) SetUnhealthyThreshold(v int32) *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig {
	s.UnhealthyThreshold = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsHealthCheckConfig) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsSlowStartConfig struct {
	// The duration of slow start.
	//
	// example:
	//
	// 30
	SlowStartDuration *int32 `json:"SlowStartDuration,omitempty" xml:"SlowStartDuration,omitempty"`
	// Specifies whether to enable slow start.
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	SlowStartEnabled *bool `json:"SlowStartEnabled,omitempty" xml:"SlowStartEnabled,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsSlowStartConfig) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsSlowStartConfig) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) GetSlowStartDuration() *int32 {
	return s.SlowStartDuration
}

func (s *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) GetSlowStartEnabled() *bool {
	return s.SlowStartEnabled
}

func (s *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) SetSlowStartDuration(v int32) *ListServerGroupsResponseBodyServerGroupsSlowStartConfig {
	s.SlowStartDuration = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) SetSlowStartEnabled(v bool) *ListServerGroupsResponseBodyServerGroupsSlowStartConfig {
	s.SlowStartEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsSlowStartConfig) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsStickySessionConfig struct {
	// The cookie configured on the server.
	//
	// example:
	//
	// B490B5EBF6F3CD402E515D22BCDA****
	Cookie *string `json:"Cookie,omitempty" xml:"Cookie,omitempty"`
	// The timeout period of the cookie. Unit: seconds. Valid values: **1*	- to **86400**.
	//
	// > This parameter takes effect only when **StickySessionEnabled*	- is set to **true*	- and **StickySessionType*	- is set to **Insert**.
	//
	// example:
	//
	// 1000
	CookieTimeout *int32 `json:"CookieTimeout,omitempty" xml:"CookieTimeout,omitempty"`
	// Indicates whether session persistence is enabled. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	StickySessionEnabled *bool `json:"StickySessionEnabled,omitempty" xml:"StickySessionEnabled,omitempty"`
	// The method used to handle cookies. Valid values:
	//
	// - **Insert**: Insert a cookie. When a client accesses the service for the first time, the load balancing inserts a cookie (that is, inserts SERVERID into the HTTP or HTTPS response message). The next time the client accesses the service with this cookie, the load balancing service forwards the request to the previously recorded backend server.
	//
	// - **Server**: Rewrite a cookie. When the load balancing detects a user-defined cookie, it rewrites the original cookie. The next time the client accesses the service with the new cookie, the load balancing service forwards the request to the previously recorded backend server.
	//
	// example:
	//
	// Insert
	StickySessionType *string `json:"StickySessionType,omitempty" xml:"StickySessionType,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsStickySessionConfig) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsStickySessionConfig) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) GetCookie() *string {
	return s.Cookie
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) GetCookieTimeout() *int32 {
	return s.CookieTimeout
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) GetStickySessionEnabled() *bool {
	return s.StickySessionEnabled
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) GetStickySessionType() *string {
	return s.StickySessionType
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) SetCookie(v string) *ListServerGroupsResponseBodyServerGroupsStickySessionConfig {
	s.Cookie = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) SetCookieTimeout(v int32) *ListServerGroupsResponseBodyServerGroupsStickySessionConfig {
	s.CookieTimeout = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) SetStickySessionEnabled(v bool) *ListServerGroupsResponseBodyServerGroupsStickySessionConfig {
	s.StickySessionEnabled = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) SetStickySessionType(v string) *ListServerGroupsResponseBodyServerGroupsStickySessionConfig {
	s.StickySessionType = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsStickySessionConfig) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsTags struct {
	// The tag key.
	//
	// example:
	//
	// Test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// Test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsTags) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsTags) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsTags) GetKey() *string {
	return s.Key
}

func (s *ListServerGroupsResponseBodyServerGroupsTags) GetValue() *string {
	return s.Value
}

func (s *ListServerGroupsResponseBodyServerGroupsTags) SetKey(v string) *ListServerGroupsResponseBodyServerGroupsTags {
	s.Key = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsTags) SetValue(v string) *ListServerGroupsResponseBodyServerGroupsTags {
	s.Value = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsTags) Validate() error {
	return dara.Validate(s)
}

type ListServerGroupsResponseBodyServerGroupsUchConfig struct {
	// The parameter type. Only QueryString is supported.
	//
	// example:
	//
	// QueryString
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The consistent hash parameter value.
	//
	// example:
	//
	// abc
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListServerGroupsResponseBodyServerGroupsUchConfig) String() string {
	return dara.Prettify(s)
}

func (s ListServerGroupsResponseBodyServerGroupsUchConfig) GoString() string {
	return s.String()
}

func (s *ListServerGroupsResponseBodyServerGroupsUchConfig) GetType() *string {
	return s.Type
}

func (s *ListServerGroupsResponseBodyServerGroupsUchConfig) GetValue() *string {
	return s.Value
}

func (s *ListServerGroupsResponseBodyServerGroupsUchConfig) SetType(v string) *ListServerGroupsResponseBodyServerGroupsUchConfig {
	s.Type = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsUchConfig) SetValue(v string) *ListServerGroupsResponseBodyServerGroupsUchConfig {
	s.Value = &v
	return s
}

func (s *ListServerGroupsResponseBodyServerGroupsUchConfig) Validate() error {
	return dara.Validate(s)
}
