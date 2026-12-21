// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetManagedCollectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollector(v *GetManagedCollectorResponseBodyCollector) *GetManagedCollectorResponseBody
	GetCollector() *GetManagedCollectorResponseBodyCollector
	SetRequestId(v string) *GetManagedCollectorResponseBody
	GetRequestId() *string
}

type GetManagedCollectorResponseBody struct {
	// The running status, effective configuration, and private network access information of the specified instance.
	Collector *GetManagedCollectorResponseBodyCollector `json:"collector,omitempty" xml:"collector,omitempty" type:"Struct"`
	// The unique identifier of the request, which is used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetManagedCollectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBody) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBody) GetCollector() *GetManagedCollectorResponseBodyCollector {
	return s.Collector
}

func (s *GetManagedCollectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetManagedCollectorResponseBody) SetCollector(v *GetManagedCollectorResponseBodyCollector) *GetManagedCollectorResponseBody {
	s.Collector = v
	return s
}

func (s *GetManagedCollectorResponseBody) SetRequestId(v string) *GetManagedCollectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetManagedCollectorResponseBody) Validate() error {
	if s.Collector != nil {
		if err := s.Collector.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedCollectorResponseBodyCollector struct {
	// Indicates whether the current effective configuration references and enables the platform ARMS trace exporter. A value of true indicates that the exporter is enabled. A value of false indicates that the exporter is disabled. This value does not indicate that the target workspace has successfully received and stored the data.
	//
	// example:
	//
	// true
	ArmsExportEnabled *bool `json:"armsExportEnabled,omitempty" xml:"armsExportEnabled,omitempty"`
	// The instance identity of the managed collector. This value is returned by the create operation. Use the same instance identity for query, update, and delete operations.
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// The open-source version number of the collector. Valid values are returned by ListManagedCollectorRuntimeVersions in the current region. When switching versions, submit the complete configYaml that matches the target version at the same time.
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// The effective native YAML of the customer. This is returned only by GetManagedCollector when includeConfig is set to true and an effective configuration exists. List queries do not return the configuration content.
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ConfigYaml *string `json:"configYaml,omitempty" xml:"configYaml,omitempty"`
	// The private access address, protocol ports, and TLS server name provided by the instance to the customer VPC.
	Endpoint *GetManagedCollectorResponseBodyCollectorEndpoint `json:"endpoint,omitempty" xml:"endpoint,omitempty" type:"Struct"`
	// The accepted revision, processing result, and desensitized reason of the latest runtime configuration change.
	LastChange *GetManagedCollectorResponseBodyCollectorLastChange `json:"lastChange,omitempty" xml:"lastChange,omitempty" type:"Struct"`
	// The name of the managed collector instance.
	//
	// example:
	//
	// production-otel-collector
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The customer VPC, vSwitch, security group, OTLP receiving protocols, and TLS credential references used by the instance.
	Network *GetManagedCollectorResponseBodyCollectorNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The Alibaba Cloud region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The instance revision number, which indicates the instance change revision accepted by the control plane. Pass the current value obtained from the query to expectedVersion during an update.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// The instance status. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. The status after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The configuration or result of delivering collector self-monitoring logs and metrics to the customer Simple Log Service project.
	Telemetry *GetManagedCollectorResponseBodyCollectorTelemetry `json:"telemetry,omitempty" xml:"telemetry,omitempty" type:"Struct"`
	// The ID of the customer VPC. The VPC must be the same as the vSwitch and security group, and the region must be the same as the instance region.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The name of the workspace. The workspace must exist in the current account and the requested region. Set this parameter to default to use the default workspace.
	//
	// example:
	//
	// default
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollector) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollector) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollector) GetArmsExportEnabled() *bool {
	return s.ArmsExportEnabled
}

func (s *GetManagedCollectorResponseBodyCollector) GetCollectorId() *string {
	return s.CollectorId
}

func (s *GetManagedCollectorResponseBodyCollector) GetCollectorVersion() *string {
	return s.CollectorVersion
}

func (s *GetManagedCollectorResponseBodyCollector) GetConfigYaml() *string {
	return s.ConfigYaml
}

func (s *GetManagedCollectorResponseBodyCollector) GetEndpoint() *GetManagedCollectorResponseBodyCollectorEndpoint {
	return s.Endpoint
}

func (s *GetManagedCollectorResponseBodyCollector) GetLastChange() *GetManagedCollectorResponseBodyCollectorLastChange {
	return s.LastChange
}

func (s *GetManagedCollectorResponseBodyCollector) GetName() *string {
	return s.Name
}

func (s *GetManagedCollectorResponseBodyCollector) GetNetwork() *GetManagedCollectorResponseBodyCollectorNetwork {
	return s.Network
}

func (s *GetManagedCollectorResponseBodyCollector) GetRegionId() *string {
	return s.RegionId
}

func (s *GetManagedCollectorResponseBodyCollector) GetRevision() *int64 {
	return s.Revision
}

func (s *GetManagedCollectorResponseBodyCollector) GetStatus() *string {
	return s.Status
}

func (s *GetManagedCollectorResponseBodyCollector) GetTelemetry() *GetManagedCollectorResponseBodyCollectorTelemetry {
	return s.Telemetry
}

func (s *GetManagedCollectorResponseBodyCollector) GetVpcId() *string {
	return s.VpcId
}

func (s *GetManagedCollectorResponseBodyCollector) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetManagedCollectorResponseBodyCollector) SetArmsExportEnabled(v bool) *GetManagedCollectorResponseBodyCollector {
	s.ArmsExportEnabled = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetCollectorId(v string) *GetManagedCollectorResponseBodyCollector {
	s.CollectorId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetCollectorVersion(v string) *GetManagedCollectorResponseBodyCollector {
	s.CollectorVersion = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetConfigYaml(v string) *GetManagedCollectorResponseBodyCollector {
	s.ConfigYaml = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetEndpoint(v *GetManagedCollectorResponseBodyCollectorEndpoint) *GetManagedCollectorResponseBodyCollector {
	s.Endpoint = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetLastChange(v *GetManagedCollectorResponseBodyCollectorLastChange) *GetManagedCollectorResponseBodyCollector {
	s.LastChange = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetName(v string) *GetManagedCollectorResponseBodyCollector {
	s.Name = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetNetwork(v *GetManagedCollectorResponseBodyCollectorNetwork) *GetManagedCollectorResponseBodyCollector {
	s.Network = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetRegionId(v string) *GetManagedCollectorResponseBodyCollector {
	s.RegionId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetRevision(v int64) *GetManagedCollectorResponseBodyCollector {
	s.Revision = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetStatus(v string) *GetManagedCollectorResponseBodyCollector {
	s.Status = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetTelemetry(v *GetManagedCollectorResponseBodyCollectorTelemetry) *GetManagedCollectorResponseBodyCollector {
	s.Telemetry = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetVpcId(v string) *GetManagedCollectorResponseBodyCollector {
	s.VpcId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) SetWorkspace(v string) *GetManagedCollectorResponseBodyCollector {
	s.Workspace = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollector) Validate() error {
	if s.Endpoint != nil {
		if err := s.Endpoint.Validate(); err != nil {
			return err
		}
	}
	if s.LastChange != nil {
		if err := s.LastChange.Validate(); err != nil {
			return err
		}
	}
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	if s.Telemetry != nil {
		if err := s.Telemetry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedCollectorResponseBodyCollectorEndpoint struct {
	// The private OTLP access address of the instance, which can be a private IP address or a domain name. The client uses this return value and the protocol ports in ports to connect. The actual address is subject to the instance return value.
	//
	// example:
	//
	// 10.0.1.10
	Host *string `json:"host,omitempty" xml:"host,omitempty"`
	// The mapping from enabled OTLP protocols to TCP port numbers. grpc corresponds to 4317, and http corresponds to 4318.
	//
	// example:
	//
	// {"grpc":4317,"http":4318}
	Ports map[string]*int64 `json:"ports,omitempty" xml:"ports,omitempty"`
	// The server name used by the client to validate the receiver TLS certificate. It is used in conjunction with the private access address.
	//
	// example:
	//
	// collector.example.com
	TlsServerName *string `json:"tlsServerName,omitempty" xml:"tlsServerName,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorEndpoint) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorEndpoint) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) GetHost() *string {
	return s.Host
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) GetPorts() map[string]*int64 {
	return s.Ports
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) GetTlsServerName() *string {
	return s.TlsServerName
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) SetHost(v string) *GetManagedCollectorResponseBodyCollectorEndpoint {
	s.Host = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) SetPorts(v map[string]*int64) *GetManagedCollectorResponseBodyCollectorEndpoint {
	s.Ports = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) SetTlsServerName(v string) *GetManagedCollectorResponseBodyCollectorEndpoint {
	s.TlsServerName = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorEndpoint) Validate() error {
	return dara.Validate(s)
}

type GetManagedCollectorResponseBodyCollectorLastChange struct {
	// The reason for the result or the desensitized diagnostic information. This parameter can be empty if there is no diagnostic reason.
	//
	// example:
	//
	// ConfigurationRestored
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The result of the latest runtime configuration change. Valid values: Pending, Succeeded, and Failed. If the instance has rolled back to the previous version and continues to run, the result of the failed change remains Failed.
	//
	// example:
	//
	// Succeeded
	Result *string `json:"result,omitempty" xml:"result,omitempty"`
	// The instance revision number, which indicates the instance change revision accepted by the control plane. Pass the current value obtained from the query to expectedVersion during an update.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorLastChange) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorLastChange) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) GetReason() *string {
	return s.Reason
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) GetResult() *string {
	return s.Result
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) GetRevision() *int64 {
	return s.Revision
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) SetReason(v string) *GetManagedCollectorResponseBodyCollectorLastChange {
	s.Reason = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) SetResult(v string) *GetManagedCollectorResponseBodyCollectorLastChange {
	s.Result = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) SetRevision(v int64) *GetManagedCollectorResponseBodyCollectorLastChange {
	s.Revision = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorLastChange) Validate() error {
	return dara.Validate(s)
}

type GetManagedCollectorResponseBodyCollectorNetwork struct {
	// The enabled OTLP receiving protocols. The collection can include grpc and http, which correspond to ports 4317 and 4318 respectively.
	//
	// example:
	//
	// ["grpc", "http"]
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// The resource specifications for running the collector. Currently, standard is supported. If omitted, the platform standard specifications are used.
	//
	// example:
	//
	// standard
	ResourceProfile *string `json:"resourceProfile,omitempty" xml:"resourceProfile,omitempty"`
	// The ID of the security group in the customer VPC. The security group must belong to the specified VPC and have corresponding network rules configured based on the receiving protocols and access sources.
	//
	// example:
	//
	// sg-uf6abcdefghijklmnopqr
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The reference name of the authorized mutual TLS credentials for the OTLP receiver. Use a reference that can be resolved by the platform. Do not submit the certificate or private key content in this parameter.
	//
	// example:
	//
	// collector-tls
	TlsSecretRef *string `json:"tlsSecretRef,omitempty" xml:"tlsSecretRef,omitempty"`
	// The ID of the vSwitch in the customer VPC, which is used to allocate the ENI address for accessing the customer network. The vSwitch must belong to the specified VPC.
	//
	// example:
	//
	// vsw-uf6abcdefghijklmnopqr
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The ID of the customer VPC. The VPC must be the same as the vSwitch and security group, and the region must be the same as the instance region.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorNetwork) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorNetwork) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetProtocols() []*string {
	return s.Protocols
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetResourceProfile() *string {
	return s.ResourceProfile
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetTlsSecretRef() *string {
	return s.TlsSecretRef
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetProtocols(v []*string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.Protocols = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetResourceProfile(v string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.ResourceProfile = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetSecurityGroupId(v string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetTlsSecretRef(v string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.TlsSecretRef = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetVSwitchId(v string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.VSwitchId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) SetVpcId(v string) *GetManagedCollectorResponseBodyCollectorNetwork {
	s.VpcId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorNetwork) Validate() error {
	return dara.Validate(s)
}

type GetManagedCollectorResponseBodyCollectorTelemetry struct {
	// Specifies whether to deliver collector self-monitoring logs and metrics to the specified customer Simple Log Service project. A value of true indicates that the delivery is enabled. A value of false indicates that the delivery is disabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The target storage, status, success time, and diagnostic reason for self-monitoring log delivery.
	Logs *GetManagedCollectorResponseBodyCollectorTelemetryLogs `json:"logs,omitempty" xml:"logs,omitempty" type:"Struct"`
	// The target storage, status, success time, and diagnostic reason for self-monitoring metrics delivery.
	Metrics *GetManagedCollectorResponseBodyCollectorTelemetryMetrics `json:"metrics,omitempty" xml:"metrics,omitempty" type:"Struct"`
	// The name of the target Simple Log Service project for customer self-monitoring logs and metrics. When delivery is enabled, use an existing and authorized project under the current account.
	//
	// example:
	//
	// collector-telemetry-example
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The region ID of the target Simple Log Service project for self-monitoring. The region ID must be the same as the actual region of the specified project.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorTelemetry) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorTelemetry) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) GetLogs() *GetManagedCollectorResponseBodyCollectorTelemetryLogs {
	return s.Logs
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) GetMetrics() *GetManagedCollectorResponseBodyCollectorTelemetryMetrics {
	return s.Metrics
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) GetProject() *string {
	return s.Project
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) GetRegionId() *string {
	return s.RegionId
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) SetEnabled(v bool) *GetManagedCollectorResponseBodyCollectorTelemetry {
	s.Enabled = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) SetLogs(v *GetManagedCollectorResponseBodyCollectorTelemetryLogs) *GetManagedCollectorResponseBodyCollectorTelemetry {
	s.Logs = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) SetMetrics(v *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) *GetManagedCollectorResponseBodyCollectorTelemetry {
	s.Metrics = v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) SetProject(v string) *GetManagedCollectorResponseBodyCollectorTelemetry {
	s.Project = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) SetRegionId(v string) *GetManagedCollectorResponseBodyCollectorTelemetry {
	s.RegionId = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetry) Validate() error {
	if s.Logs != nil {
		if err := s.Logs.Validate(); err != nil {
			return err
		}
	}
	if s.Metrics != nil {
		if err := s.Metrics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetManagedCollectorResponseBodyCollectorTelemetryLogs struct {
	// The self-monitoring delivery status. Valid values: Disabled, Pending, Active, and Failed. The latest successful delivery time is separately indicated by lastDeliveredAt.
	//
	// example:
	//
	// Active
	DeliveryStatus *string `json:"deliveryStatus,omitempty" xml:"deliveryStatus,omitempty"`
	// The time when data was last successfully delivered, in UTC ISO 8601 format, such as 2026-12-10T02:00:00Z. This parameter can be empty if no successful delivery has been observed.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	LastDeliveredAt *string `json:"lastDeliveredAt,omitempty" xml:"lastDeliveredAt,omitempty"`
	// The desensitized reason why the self-monitoring delivery has not succeeded or failed. This parameter can be empty during normal delivery.
	//
	// example:
	//
	// WaitingForLogSample
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The name of the target storage maintained by the platform in the specified customer project. The storage is a Logstore for logs and a Metricstore for metrics. The actual return value prevails.
	//
	// example:
	//
	// managed-collector-logs-0123456789abcdef
	Store *string `json:"store,omitempty" xml:"store,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorTelemetryLogs) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorTelemetryLogs) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) GetDeliveryStatus() *string {
	return s.DeliveryStatus
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) GetLastDeliveredAt() *string {
	return s.LastDeliveredAt
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) GetReason() *string {
	return s.Reason
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) GetStore() *string {
	return s.Store
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) SetDeliveryStatus(v string) *GetManagedCollectorResponseBodyCollectorTelemetryLogs {
	s.DeliveryStatus = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) SetLastDeliveredAt(v string) *GetManagedCollectorResponseBodyCollectorTelemetryLogs {
	s.LastDeliveredAt = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) SetReason(v string) *GetManagedCollectorResponseBodyCollectorTelemetryLogs {
	s.Reason = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) SetStore(v string) *GetManagedCollectorResponseBodyCollectorTelemetryLogs {
	s.Store = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryLogs) Validate() error {
	return dara.Validate(s)
}

type GetManagedCollectorResponseBodyCollectorTelemetryMetrics struct {
	// The self-monitoring delivery status. Valid values: Disabled, Pending, Active, and Failed. The latest successful delivery time is separately indicated by lastDeliveredAt.
	//
	// example:
	//
	// Active
	DeliveryStatus *string `json:"deliveryStatus,omitempty" xml:"deliveryStatus,omitempty"`
	// The time when data was last successfully delivered, in UTC ISO 8601 format, such as 2026-12-10T02:00:00Z. This parameter can be empty if no successful delivery has been observed.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	LastDeliveredAt *string `json:"lastDeliveredAt,omitempty" xml:"lastDeliveredAt,omitempty"`
	// The desensitized reason why the self-monitoring delivery has not succeeded or failed. This parameter can be empty during normal delivery.
	//
	// example:
	//
	// WaitingForLogSample
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The name of the target storage maintained by the platform in the specified customer project. The storage is a Logstore for logs and a Metricstore for metrics. The actual return value prevails.
	//
	// example:
	//
	// managed-collector-logs-0123456789abcdef
	Store *string `json:"store,omitempty" xml:"store,omitempty"`
}

func (s GetManagedCollectorResponseBodyCollectorTelemetryMetrics) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorResponseBodyCollectorTelemetryMetrics) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) GetDeliveryStatus() *string {
	return s.DeliveryStatus
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) GetLastDeliveredAt() *string {
	return s.LastDeliveredAt
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) GetReason() *string {
	return s.Reason
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) GetStore() *string {
	return s.Store
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) SetDeliveryStatus(v string) *GetManagedCollectorResponseBodyCollectorTelemetryMetrics {
	s.DeliveryStatus = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) SetLastDeliveredAt(v string) *GetManagedCollectorResponseBodyCollectorTelemetryMetrics {
	s.LastDeliveredAt = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) SetReason(v string) *GetManagedCollectorResponseBodyCollectorTelemetryMetrics {
	s.Reason = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) SetStore(v string) *GetManagedCollectorResponseBodyCollectorTelemetryMetrics {
	s.Store = &v
	return s
}

func (s *GetManagedCollectorResponseBodyCollectorTelemetryMetrics) Validate() error {
	return dara.Validate(s)
}
