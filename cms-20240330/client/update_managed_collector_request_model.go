// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateManagedCollectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateManagedCollectorRequest
	GetClientToken() *string
	SetCollectorVersion(v string) *UpdateManagedCollectorRequest
	GetCollectorVersion() *string
	SetConfigYaml(v string) *UpdateManagedCollectorRequest
	GetConfigYaml() *string
	SetDryRun(v bool) *UpdateManagedCollectorRequest
	GetDryRun() *bool
	SetExpectedVersion(v int64) *UpdateManagedCollectorRequest
	GetExpectedVersion() *int64
	SetProtocols(v []*string) *UpdateManagedCollectorRequest
	GetProtocols() []*string
	SetRestorePrevious(v bool) *UpdateManagedCollectorRequest
	GetRestorePrevious() *bool
	SetTelemetry(v *UpdateManagedCollectorRequestTelemetry) *UpdateManagedCollectorRequest
	GetTelemetry() *UpdateManagedCollectorRequestTelemetry
	SetTlsSecretRef(v string) *UpdateManagedCollectorRequest
	GetTlsSecretRef() *string
}

type UpdateManagedCollectorRequest struct {
	// The idempotency token. It is required for create and update requests that are not dry runs. The length is 1 to 64 printable ASCII characters. Use the original value when retrying the same request, and use a new value for different configuration changes.
	//
	// example:
	//
	// collector-create-20261210-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The open-source version number of the Collector. Valid values are returned by ListManagedCollectorRuntimeVersions in the current region. When switching versions, submit the complete configYaml that matches the target version at the same time.
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// The complete native YAML string used by this version of the Collector. The UTF-8 encoded size must not exceed 256 KiB. The OTLP receiver protocols must be consistent with the selected protocols. The trace pipeline can reference the platform-injected otlp_grpc or arms exporter.
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ConfigYaml *string `json:"configYaml,omitempty" xml:"configYaml,omitempty"`
	// Specifies whether to perform a control plane dry run only. A value of true returns only the dry run results without creating or updating the instance. A value of false accepts the actual changes. Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
	// The instance revision number for concurrency validation. Call GetManagedCollector to obtain the collector.revision value and pass it as is. If the revision does not match, the current update is not accepted.
	//
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// The set of enabled OTLP receiving protocols. It can include grpc and http, which correspond to ports 4317 and 4318, respectively.
	//
	// example:
	//
	// ["grpc", "http"]
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// Specifies whether to restore the previous running configuration. If set to true, do not submit it together with new values for collectorVersion, configYaml, protocols, or tlsSecretRef. Default value: false.
	//
	// example:
	//
	// false
	RestorePrevious *bool `json:"restorePrevious,omitempty" xml:"restorePrevious,omitempty"`
	// The configurations or results of delivering Collector self-monitoring logs and metrics to the customer\"s Simple Log Service (SLS) project.
	Telemetry *UpdateManagedCollectorRequestTelemetry `json:"telemetry,omitempty" xml:"telemetry,omitempty" type:"Struct"`
	// The reference name of the authorized mutual TLS credentials for the OTLP receiver. Use a reference that can be resolved by the platform. Do not submit the certificate or private key content in this parameter.
	//
	// example:
	//
	// collector-tls
	TlsSecretRef *string `json:"tlsSecretRef,omitempty" xml:"tlsSecretRef,omitempty"`
}

func (s UpdateManagedCollectorRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorRequest) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateManagedCollectorRequest) GetCollectorVersion() *string {
	return s.CollectorVersion
}

func (s *UpdateManagedCollectorRequest) GetConfigYaml() *string {
	return s.ConfigYaml
}

func (s *UpdateManagedCollectorRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateManagedCollectorRequest) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *UpdateManagedCollectorRequest) GetProtocols() []*string {
	return s.Protocols
}

func (s *UpdateManagedCollectorRequest) GetRestorePrevious() *bool {
	return s.RestorePrevious
}

func (s *UpdateManagedCollectorRequest) GetTelemetry() *UpdateManagedCollectorRequestTelemetry {
	return s.Telemetry
}

func (s *UpdateManagedCollectorRequest) GetTlsSecretRef() *string {
	return s.TlsSecretRef
}

func (s *UpdateManagedCollectorRequest) SetClientToken(v string) *UpdateManagedCollectorRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetCollectorVersion(v string) *UpdateManagedCollectorRequest {
	s.CollectorVersion = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetConfigYaml(v string) *UpdateManagedCollectorRequest {
	s.ConfigYaml = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetDryRun(v bool) *UpdateManagedCollectorRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetExpectedVersion(v int64) *UpdateManagedCollectorRequest {
	s.ExpectedVersion = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetProtocols(v []*string) *UpdateManagedCollectorRequest {
	s.Protocols = v
	return s
}

func (s *UpdateManagedCollectorRequest) SetRestorePrevious(v bool) *UpdateManagedCollectorRequest {
	s.RestorePrevious = &v
	return s
}

func (s *UpdateManagedCollectorRequest) SetTelemetry(v *UpdateManagedCollectorRequestTelemetry) *UpdateManagedCollectorRequest {
	s.Telemetry = v
	return s
}

func (s *UpdateManagedCollectorRequest) SetTlsSecretRef(v string) *UpdateManagedCollectorRequest {
	s.TlsSecretRef = &v
	return s
}

func (s *UpdateManagedCollectorRequest) Validate() error {
	if s.Telemetry != nil {
		if err := s.Telemetry.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateManagedCollectorRequestTelemetry struct {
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
	// The region ID of the destination SLS project for self-monitoring. It must be consistent with the actual region of the specified project.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s UpdateManagedCollectorRequestTelemetry) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorRequestTelemetry) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorRequestTelemetry) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateManagedCollectorRequestTelemetry) GetProject() *string {
	return s.Project
}

func (s *UpdateManagedCollectorRequestTelemetry) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateManagedCollectorRequestTelemetry) SetEnabled(v bool) *UpdateManagedCollectorRequestTelemetry {
	s.Enabled = &v
	return s
}

func (s *UpdateManagedCollectorRequestTelemetry) SetProject(v string) *UpdateManagedCollectorRequestTelemetry {
	s.Project = &v
	return s
}

func (s *UpdateManagedCollectorRequestTelemetry) SetRegionId(v string) *UpdateManagedCollectorRequestTelemetry {
	s.RegionId = &v
	return s
}

func (s *UpdateManagedCollectorRequestTelemetry) Validate() error {
	return dara.Validate(s)
}
