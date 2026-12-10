// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*ListManagedCollectorsResponseBodyItems) *ListManagedCollectorsResponseBody
	GetItems() []*ListManagedCollectorsResponseBodyItems
	SetMaxResults(v int32) *ListManagedCollectorsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListManagedCollectorsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListManagedCollectorsResponseBody
	GetRequestId() *string
}

type ListManagedCollectorsResponseBody struct {
	// The query results on the current page. To query the next page, use the nextToken value in the response.
	Items []*ListManagedCollectorsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The actual page size used. If omitted or set to 0, the default value 20 is used. The maximum value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Do not specify this parameter in the first request. For subsequent requests, use the nextToken value returned from the previous response. Make sure that the account, region, workspace, and filter conditions remain the same. An empty response indicates that no more pages exist. The example only demonstrates the encoding format. Do not manually construct the token for actual requests.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDptYy0wMTIzNDU2Nzg5YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZg
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request. This ID is used to locate server-side requests and troubleshoot issues.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListManagedCollectorsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBody) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBody) GetItems() []*ListManagedCollectorsResponseBodyItems {
	return s.Items
}

func (s *ListManagedCollectorsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListManagedCollectorsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListManagedCollectorsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListManagedCollectorsResponseBody) SetItems(v []*ListManagedCollectorsResponseBodyItems) *ListManagedCollectorsResponseBody {
	s.Items = v
	return s
}

func (s *ListManagedCollectorsResponseBody) SetMaxResults(v int32) *ListManagedCollectorsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListManagedCollectorsResponseBody) SetNextToken(v string) *ListManagedCollectorsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListManagedCollectorsResponseBody) SetRequestId(v string) *ListManagedCollectorsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListManagedCollectorsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListManagedCollectorsResponseBodyItems struct {
	// Indicates whether the current active configuration references and enables the platform ARMS trace exporter. A value of true indicates that the exporter is enabled. A value of false indicates that the exporter is disabled. This value does not indicate whether the target workspace has successfully received and stored the data.
	//
	// example:
	//
	// true
	ArmsExportEnabled *bool `json:"armsExportEnabled,omitempty" xml:"armsExportEnabled,omitempty"`
	// The identity of the managed Collector instance. This value is returned by the create operation. Use the same instance identity for query, update, and delete operations.
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// The open-source version number of the Collector. Valid values are returned by the ListManagedCollectorRuntimeVersions operation in the current region. When switching versions, submit the complete configYaml that matches the target version at the same time.
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// The active native YAML configuration provided by the customer. This is returned only by the GetManagedCollector operation when includeConfig is set to true and an active configuration exists. List queries do not return the configuration content.
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ConfigYaml *string `json:"configYaml,omitempty" xml:"configYaml,omitempty"`
	// The private access address, protocol ports, and TLS server name provided by the instance to the customer VPC.
	Endpoint *ListManagedCollectorsResponseBodyItemsEndpoint `json:"endpoint,omitempty" xml:"endpoint,omitempty" type:"Struct"`
	// The accepted revision, processing result, and desensitized reason for the latest runtime configuration change.
	LastChange *ListManagedCollectorsResponseBodyItemsLastChange `json:"lastChange,omitempty" xml:"lastChange,omitempty" type:"Struct"`
	// The name of the managed Collector instance.
	//
	// example:
	//
	// production-otel-collector
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The customer VPC, vSwitch, security group, OTLP receiving protocols, and TLS credential references used by the instance.
	Network *ListManagedCollectorsResponseBodyItemsNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
	// The Alibaba Cloud region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The instance revision number, which indicates the revision of instance changes accepted by the control plane. When updating the instance, pass the current value obtained from a query to expectedVersion.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// Instance status of the instance. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. Instance status after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The configuration or result of delivering Collector self-monitoring logs and metrics to the customer Simple Log Service (SLS) project.
	Telemetry *ListManagedCollectorsResponseBodyItemsTelemetry `json:"telemetry,omitempty" xml:"telemetry,omitempty" type:"Struct"`
	// The ID of the virtual private cloud (VPC). The VPC must be the same as the VPC to which the vSwitch and security group belong, and the region must be the same as the region of the instance.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The name of the workspace. The workspace must exist in the current account and the requested region. To use the default workspace, set this parameter to default.
	//
	// example:
	//
	// default
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItems) GetArmsExportEnabled() *bool {
	return s.ArmsExportEnabled
}

func (s *ListManagedCollectorsResponseBodyItems) GetCollectorId() *string {
	return s.CollectorId
}

func (s *ListManagedCollectorsResponseBodyItems) GetCollectorVersion() *string {
	return s.CollectorVersion
}

func (s *ListManagedCollectorsResponseBodyItems) GetConfigYaml() *string {
	return s.ConfigYaml
}

func (s *ListManagedCollectorsResponseBodyItems) GetEndpoint() *ListManagedCollectorsResponseBodyItemsEndpoint {
	return s.Endpoint
}

func (s *ListManagedCollectorsResponseBodyItems) GetLastChange() *ListManagedCollectorsResponseBodyItemsLastChange {
	return s.LastChange
}

func (s *ListManagedCollectorsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListManagedCollectorsResponseBodyItems) GetNetwork() *ListManagedCollectorsResponseBodyItemsNetwork {
	return s.Network
}

func (s *ListManagedCollectorsResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *ListManagedCollectorsResponseBodyItems) GetRevision() *int64 {
	return s.Revision
}

func (s *ListManagedCollectorsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListManagedCollectorsResponseBodyItems) GetTelemetry() *ListManagedCollectorsResponseBodyItemsTelemetry {
	return s.Telemetry
}

func (s *ListManagedCollectorsResponseBodyItems) GetVpcId() *string {
	return s.VpcId
}

func (s *ListManagedCollectorsResponseBodyItems) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListManagedCollectorsResponseBodyItems) SetArmsExportEnabled(v bool) *ListManagedCollectorsResponseBodyItems {
	s.ArmsExportEnabled = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetCollectorId(v string) *ListManagedCollectorsResponseBodyItems {
	s.CollectorId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetCollectorVersion(v string) *ListManagedCollectorsResponseBodyItems {
	s.CollectorVersion = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetConfigYaml(v string) *ListManagedCollectorsResponseBodyItems {
	s.ConfigYaml = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetEndpoint(v *ListManagedCollectorsResponseBodyItemsEndpoint) *ListManagedCollectorsResponseBodyItems {
	s.Endpoint = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetLastChange(v *ListManagedCollectorsResponseBodyItemsLastChange) *ListManagedCollectorsResponseBodyItems {
	s.LastChange = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetName(v string) *ListManagedCollectorsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetNetwork(v *ListManagedCollectorsResponseBodyItemsNetwork) *ListManagedCollectorsResponseBodyItems {
	s.Network = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetRegionId(v string) *ListManagedCollectorsResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetRevision(v int64) *ListManagedCollectorsResponseBodyItems {
	s.Revision = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetStatus(v string) *ListManagedCollectorsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetTelemetry(v *ListManagedCollectorsResponseBodyItemsTelemetry) *ListManagedCollectorsResponseBodyItems {
	s.Telemetry = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetVpcId(v string) *ListManagedCollectorsResponseBodyItems {
	s.VpcId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) SetWorkspace(v string) *ListManagedCollectorsResponseBodyItems {
	s.Workspace = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItems) Validate() error {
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

type ListManagedCollectorsResponseBodyItemsEndpoint struct {
	// The private OTLP access address of the instance, which can be a private IP address or a domain name. The client uses this value and the protocol ports in ports to establish a connection. The actual address is subject to the value returned by the instance.
	//
	// example:
	//
	// 10.0.1.10
	Host *string `json:"host,omitempty" xml:"host,omitempty"`
	// The mapping from enabled OTLP protocols to TCP port numbers. The grpc protocol corresponds to port 4317, and the http protocol corresponds to port 4318.
	//
	// example:
	//
	// {"grpc":4317,"http":4318}
	Ports map[string]*int64 `json:"ports,omitempty" xml:"ports,omitempty"`
	// The server name used by the client to validate the TLS certificate of the receiver. This is used in conjunction with the private access address.
	//
	// example:
	//
	// collector.example.com
	TlsServerName *string `json:"tlsServerName,omitempty" xml:"tlsServerName,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsEndpoint) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsEndpoint) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) GetHost() *string {
	return s.Host
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) GetPorts() map[string]*int64 {
	return s.Ports
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) GetTlsServerName() *string {
	return s.TlsServerName
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) SetHost(v string) *ListManagedCollectorsResponseBodyItemsEndpoint {
	s.Host = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) SetPorts(v map[string]*int64) *ListManagedCollectorsResponseBodyItemsEndpoint {
	s.Ports = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) SetTlsServerName(v string) *ListManagedCollectorsResponseBodyItemsEndpoint {
	s.TlsServerName = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsEndpoint) Validate() error {
	return dara.Validate(s)
}

type ListManagedCollectorsResponseBodyItemsLastChange struct {
	// The reason for the result or the desensitized diagnostic information. This field can be empty if no diagnostic reason is available.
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
	// The instance revision number, which indicates the revision of instance changes accepted by the control plane. When updating the instance, pass the current value obtained from a query to expectedVersion.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsLastChange) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsLastChange) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) GetReason() *string {
	return s.Reason
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) GetResult() *string {
	return s.Result
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) GetRevision() *int64 {
	return s.Revision
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) SetReason(v string) *ListManagedCollectorsResponseBodyItemsLastChange {
	s.Reason = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) SetResult(v string) *ListManagedCollectorsResponseBodyItemsLastChange {
	s.Result = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) SetRevision(v int64) *ListManagedCollectorsResponseBodyItemsLastChange {
	s.Revision = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsLastChange) Validate() error {
	return dara.Validate(s)
}

type ListManagedCollectorsResponseBodyItemsNetwork struct {
	// The set of enabled OTLP receiving protocols. Valid values include grpc and http, which correspond to ports 4317 and 4318, respectively.
	//
	// example:
	//
	// ["grpc", "http"]
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// The resource profile for running the Collector. Currently, only standard is supported. If omitted, the platform standard profile is used.
	//
	// example:
	//
	// standard
	ResourceProfile *string `json:"resourceProfile,omitempty" xml:"resourceProfile,omitempty"`
	// The ID of the security group in the customer VPC. It must belong to the specified vpcId and have appropriate network rules configured based on the receiving protocols and access sources.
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
	// The ID of the vSwitch in the customer VPC. This vSwitch is used to allocate network interface addresses for accessing the customer network. It must belong to the specified vpcId.
	//
	// example:
	//
	// vsw-uf6abcdefghijklmnopqr
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The ID of the virtual private cloud (VPC). The VPC must be the same as the VPC to which the vSwitch and security group belong, and the region must be the same as the region of the instance.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsNetwork) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsNetwork) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetProtocols() []*string {
	return s.Protocols
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetResourceProfile() *string {
	return s.ResourceProfile
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetTlsSecretRef() *string {
	return s.TlsSecretRef
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetProtocols(v []*string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.Protocols = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetResourceProfile(v string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.ResourceProfile = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetSecurityGroupId(v string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetTlsSecretRef(v string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.TlsSecretRef = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetVSwitchId(v string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.VSwitchId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) SetVpcId(v string) *ListManagedCollectorsResponseBodyItemsNetwork {
	s.VpcId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsNetwork) Validate() error {
	return dara.Validate(s)
}

type ListManagedCollectorsResponseBodyItemsTelemetry struct {
	// Specifies whether to deliver Collector self-monitoring logs and metrics to the specified customer SLS project. A value of true indicates that the delivery is enabled. A value of false indicates that the delivery is disabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The target storage, status, success time, and diagnostic reason for self-monitoring log delivery.
	Logs *ListManagedCollectorsResponseBodyItemsTelemetryLogs `json:"logs,omitempty" xml:"logs,omitempty" type:"Struct"`
	// The target storage, status, success time, and diagnostic reason for the delivery of monitoring metrics for self-monitoring.
	Metrics *ListManagedCollectorsResponseBodyItemsTelemetryMetrics `json:"metrics,omitempty" xml:"metrics,omitempty" type:"Struct"`
	// The name of the target SLS project for customer self-monitoring logs and metrics. When delivery is enabled, use an existing and authorized project under the current account.
	//
	// example:
	//
	// collector-telemetry-example
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The region ID of the target SLS project for self-monitoring. This must match the actual region of the specified project.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsTelemetry) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsTelemetry) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) GetLogs() *ListManagedCollectorsResponseBodyItemsTelemetryLogs {
	return s.Logs
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) GetMetrics() *ListManagedCollectorsResponseBodyItemsTelemetryMetrics {
	return s.Metrics
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) GetProject() *string {
	return s.Project
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) GetRegionId() *string {
	return s.RegionId
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) SetEnabled(v bool) *ListManagedCollectorsResponseBodyItemsTelemetry {
	s.Enabled = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) SetLogs(v *ListManagedCollectorsResponseBodyItemsTelemetryLogs) *ListManagedCollectorsResponseBodyItemsTelemetry {
	s.Logs = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) SetMetrics(v *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) *ListManagedCollectorsResponseBodyItemsTelemetry {
	s.Metrics = v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) SetProject(v string) *ListManagedCollectorsResponseBodyItemsTelemetry {
	s.Project = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) SetRegionId(v string) *ListManagedCollectorsResponseBodyItemsTelemetry {
	s.RegionId = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetry) Validate() error {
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

type ListManagedCollectorsResponseBodyItemsTelemetryLogs struct {
	// The self-monitoring delivery status. Valid values: Disabled, Pending, Active, and Failed. The time of the latest successful delivery is separately indicated by lastDeliveredAt.
	//
	// example:
	//
	// Active
	DeliveryStatus *string `json:"deliveryStatus,omitempty" xml:"deliveryStatus,omitempty"`
	// The time when data was last successfully delivered, in UTC ISO 8601 format, such as 2026-12-10T02:00:00Z. This field can be empty if no successful delivery has been observed.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	LastDeliveredAt *string `json:"lastDeliveredAt,omitempty" xml:"lastDeliveredAt,omitempty"`
	// The desensitized reason why self-monitoring delivery has not succeeded or failed. This field can be empty during normal delivery.
	//
	// example:
	//
	// WaitingForLogSample
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The name of the target store maintained by the platform in the specified customer project. The store is a Logstore for logs and a MetricStore for metrics. The actual value returned prevails.
	//
	// example:
	//
	// managed-collector-logs-0123456789abcdef
	Store *string `json:"store,omitempty" xml:"store,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsTelemetryLogs) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsTelemetryLogs) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) GetDeliveryStatus() *string {
	return s.DeliveryStatus
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) GetLastDeliveredAt() *string {
	return s.LastDeliveredAt
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) GetReason() *string {
	return s.Reason
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) GetStore() *string {
	return s.Store
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) SetDeliveryStatus(v string) *ListManagedCollectorsResponseBodyItemsTelemetryLogs {
	s.DeliveryStatus = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) SetLastDeliveredAt(v string) *ListManagedCollectorsResponseBodyItemsTelemetryLogs {
	s.LastDeliveredAt = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) SetReason(v string) *ListManagedCollectorsResponseBodyItemsTelemetryLogs {
	s.Reason = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) SetStore(v string) *ListManagedCollectorsResponseBodyItemsTelemetryLogs {
	s.Store = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryLogs) Validate() error {
	return dara.Validate(s)
}

type ListManagedCollectorsResponseBodyItemsTelemetryMetrics struct {
	// The self-monitoring delivery status. Valid values: Disabled, Pending, Active, and Failed. The time of the latest successful delivery is separately indicated by lastDeliveredAt.
	//
	// example:
	//
	// Active
	DeliveryStatus *string `json:"deliveryStatus,omitempty" xml:"deliveryStatus,omitempty"`
	// The time when data was last successfully delivered, in UTC ISO 8601 format, such as 2026-12-10T02:00:00Z. This field can be empty if no successful delivery has been observed.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	LastDeliveredAt *string `json:"lastDeliveredAt,omitempty" xml:"lastDeliveredAt,omitempty"`
	// The desensitized reason why self-monitoring delivery has not succeeded or failed. This field can be empty during normal delivery.
	//
	// example:
	//
	// WaitingForLogSample
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The name of the target store maintained by the platform in the specified customer project. The store is a Logstore for logs and a MetricStore for metrics. The actual value returned prevails.
	//
	// example:
	//
	// managed-collector-logs-0123456789abcdef
	Store *string `json:"store,omitempty" xml:"store,omitempty"`
}

func (s ListManagedCollectorsResponseBodyItemsTelemetryMetrics) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsResponseBodyItemsTelemetryMetrics) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) GetDeliveryStatus() *string {
	return s.DeliveryStatus
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) GetLastDeliveredAt() *string {
	return s.LastDeliveredAt
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) GetReason() *string {
	return s.Reason
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) GetStore() *string {
	return s.Store
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) SetDeliveryStatus(v string) *ListManagedCollectorsResponseBodyItemsTelemetryMetrics {
	s.DeliveryStatus = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) SetLastDeliveredAt(v string) *ListManagedCollectorsResponseBodyItemsTelemetryMetrics {
	s.LastDeliveredAt = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) SetReason(v string) *ListManagedCollectorsResponseBodyItemsTelemetryMetrics {
	s.Reason = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) SetStore(v string) *ListManagedCollectorsResponseBodyItemsTelemetryMetrics {
	s.Store = &v
	return s
}

func (s *ListManagedCollectorsResponseBodyItemsTelemetryMetrics) Validate() error {
	return dara.Validate(s)
}
