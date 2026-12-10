// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateManagedCollectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateManagedCollectorRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateManagedCollectorRequest
	GetDryRun() *bool
	SetName(v string) *CreateManagedCollectorRequest
	GetName() *string
	SetSpec(v *CreateManagedCollectorRequestSpec) *CreateManagedCollectorRequest
	GetSpec() *CreateManagedCollectorRequestSpec
	SetTelemetry(v *CreateManagedCollectorRequestTelemetry) *CreateManagedCollectorRequest
	GetTelemetry() *CreateManagedCollectorRequestTelemetry
}

type CreateManagedCollectorRequest struct {
	// The idempotency token. This parameter is required for create and update requests that are not dry runs. The token must be 1 to 64 characters in length and can contain only printable ASCII characters. Use the same token when you retry the same request, and use a new token for different configuration changes.
	//
	// example:
	//
	// collector-create-20261210-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Specifies whether to perform only a control plane dry run. Valid values:
	//
	// - true: Only the dry run result is returned. The instance is not created or updated.
	//
	// - false: The actual changes are processed.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
	// The name of the managed Collector instance.
	//
	// example:
	//
	// production-otel-collector
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The initial runtime version, complete native YAML, and customer network configuration of the instance.
	Spec *CreateManagedCollectorRequestSpec `json:"spec,omitempty" xml:"spec,omitempty" type:"Struct"`
	// The configuration or result of delivering Collector self-monitoring logs and metrics to a customer Simple Log Service (SLS) project.
	Telemetry *CreateManagedCollectorRequestTelemetry `json:"telemetry,omitempty" xml:"telemetry,omitempty" type:"Struct"`
}

func (s CreateManagedCollectorRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorRequest) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateManagedCollectorRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateManagedCollectorRequest) GetName() *string {
	return s.Name
}

func (s *CreateManagedCollectorRequest) GetSpec() *CreateManagedCollectorRequestSpec {
	return s.Spec
}

func (s *CreateManagedCollectorRequest) GetTelemetry() *CreateManagedCollectorRequestTelemetry {
	return s.Telemetry
}

func (s *CreateManagedCollectorRequest) SetClientToken(v string) *CreateManagedCollectorRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateManagedCollectorRequest) SetDryRun(v bool) *CreateManagedCollectorRequest {
	s.DryRun = &v
	return s
}

func (s *CreateManagedCollectorRequest) SetName(v string) *CreateManagedCollectorRequest {
	s.Name = &v
	return s
}

func (s *CreateManagedCollectorRequest) SetSpec(v *CreateManagedCollectorRequestSpec) *CreateManagedCollectorRequest {
	s.Spec = v
	return s
}

func (s *CreateManagedCollectorRequest) SetTelemetry(v *CreateManagedCollectorRequestTelemetry) *CreateManagedCollectorRequest {
	s.Telemetry = v
	return s
}

func (s *CreateManagedCollectorRequest) Validate() error {
	if s.Spec != nil {
		if err := s.Spec.Validate(); err != nil {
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

type CreateManagedCollectorRequestSpec struct {
	// The open source version number of the Collector. Valid values are returned by the ListManagedCollectorRuntimeVersions operation in the current region. When you switch versions, you must also submit a complete configYaml that matches the target version.
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// The complete native YAML string used by this version of the Collector. The UTF-8 encoded string cannot exceed 256 KiB in size. The OTLP receiver protocol must be consistent with the selected protocols. The trace pipeline can reference the platform-injected otlp_grpc or arms exporter.
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ConfigYaml *string `json:"configYaml,omitempty" xml:"configYaml,omitempty"`
	// The customer VPC, vSwitch, security group, OTLP receiver protocols, and TLS credential references used by the instance.
	Network *CreateManagedCollectorRequestSpecNetwork `json:"network,omitempty" xml:"network,omitempty" type:"Struct"`
}

func (s CreateManagedCollectorRequestSpec) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorRequestSpec) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorRequestSpec) GetCollectorVersion() *string {
	return s.CollectorVersion
}

func (s *CreateManagedCollectorRequestSpec) GetConfigYaml() *string {
	return s.ConfigYaml
}

func (s *CreateManagedCollectorRequestSpec) GetNetwork() *CreateManagedCollectorRequestSpecNetwork {
	return s.Network
}

func (s *CreateManagedCollectorRequestSpec) SetCollectorVersion(v string) *CreateManagedCollectorRequestSpec {
	s.CollectorVersion = &v
	return s
}

func (s *CreateManagedCollectorRequestSpec) SetConfigYaml(v string) *CreateManagedCollectorRequestSpec {
	s.ConfigYaml = &v
	return s
}

func (s *CreateManagedCollectorRequestSpec) SetNetwork(v *CreateManagedCollectorRequestSpecNetwork) *CreateManagedCollectorRequestSpec {
	s.Network = v
	return s
}

func (s *CreateManagedCollectorRequestSpec) Validate() error {
	if s.Network != nil {
		if err := s.Network.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateManagedCollectorRequestSpecNetwork struct {
	// The set of enabled OTLP receiver protocols. Valid values include grpc and http, which correspond to ports 4317 and 4318, respectively.
	//
	// example:
	//
	// ["grpc", "http"]
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// The resource specifications for running the Collector. Currently, only standard is supported. If this parameter is omitted, the platform standard specifications are used.
	//
	// example:
	//
	// standard
	ResourceProfile *string `json:"resourceProfile,omitempty" xml:"resourceProfile,omitempty"`
	// The ID of the security group in the customer VPC. The security group must belong to the specified vpcId. Configure appropriate network rules based on the receiver protocols and access sources.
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
	// The ID of the vSwitch in the customer VPC. The vSwitch is used to allocate the IP address of the elastic network interface (ENI) that connects to the customer network. The vSwitch must belong to the specified vpcId.
	//
	// example:
	//
	// vsw-uf6abcdefghijklmnopqr
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The ID of the customer VPC. The VPC must be the same as the VPC to which the vSwitch and security group belong, and the region must be the same as the instance region.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s CreateManagedCollectorRequestSpecNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorRequestSpecNetwork) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetProtocols() []*string {
	return s.Protocols
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetResourceProfile() *string {
	return s.ResourceProfile
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetTlsSecretRef() *string {
	return s.TlsSecretRef
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateManagedCollectorRequestSpecNetwork) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetProtocols(v []*string) *CreateManagedCollectorRequestSpecNetwork {
	s.Protocols = v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetResourceProfile(v string) *CreateManagedCollectorRequestSpecNetwork {
	s.ResourceProfile = &v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetSecurityGroupId(v string) *CreateManagedCollectorRequestSpecNetwork {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetTlsSecretRef(v string) *CreateManagedCollectorRequestSpecNetwork {
	s.TlsSecretRef = &v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetVSwitchId(v string) *CreateManagedCollectorRequestSpecNetwork {
	s.VSwitchId = &v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) SetVpcId(v string) *CreateManagedCollectorRequestSpecNetwork {
	s.VpcId = &v
	return s
}

func (s *CreateManagedCollectorRequestSpecNetwork) Validate() error {
	return dara.Validate(s)
}

type CreateManagedCollectorRequestTelemetry struct {
	// Specifies whether to deliver Collector self-monitoring logs and metrics to the specified customer SLS project. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the destination SLS project for customer self-monitoring logs and metrics. When delivery is enabled, use an existing and authorized project under the current account.
	//
	// example:
	//
	// collector-telemetry-example
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The region ID of the destination SLS project for self-monitoring. The region ID must be the same as the actual region of the specified project.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s CreateManagedCollectorRequestTelemetry) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorRequestTelemetry) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorRequestTelemetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateManagedCollectorRequestTelemetry) GetProject() *string {
	return s.Project
}

func (s *CreateManagedCollectorRequestTelemetry) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateManagedCollectorRequestTelemetry) SetEnabled(v bool) *CreateManagedCollectorRequestTelemetry {
	s.Enabled = &v
	return s
}

func (s *CreateManagedCollectorRequestTelemetry) SetProject(v string) *CreateManagedCollectorRequestTelemetry {
	s.Project = &v
	return s
}

func (s *CreateManagedCollectorRequestTelemetry) SetRegionId(v string) *CreateManagedCollectorRequestTelemetry {
	s.RegionId = &v
	return s
}

func (s *CreateManagedCollectorRequestTelemetry) Validate() error {
	return dara.Validate(s)
}
