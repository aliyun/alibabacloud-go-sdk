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
	// 幂等令牌，非预检的创建和修改请求须提供。长度为 1 至 64 个可见 ASCII 字符；同一请求重试时沿用原值，不同配置变更使用新值。
	//
	// example:
	//
	// collector-create-20261210-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Collector 开源版本号。可选值由当前地域的 ListManagedCollectorRuntimeVersions 返回；切换版本时同时提交与目标版本匹配的完整 configYaml。
	//
	// example:
	//
	// 0.165.0
	CollectorVersion *string `json:"collectorVersion,omitempty" xml:"collectorVersion,omitempty"`
	// 该版本 Collector 使用的完整原生 YAML 字符串，UTF-8 编码不超过 256 KiB。OTLP receiver 协议须与选定的 protocols 一致；Trace pipeline 可引用平台注入的 otlp_grpc/arms exporter。
	//
	// example:
	//
	// receivers:\n  otlp:\n    protocols:\n      grpc: {}\n      http: {}\nprocessors:\n  batch: {}\nservice:\n  pipelines:\n    traces:\n      receivers: [otlp]\n      processors: [batch]\n      exporters: [otlp_grpc/arms]\n
	ConfigYaml *string `json:"configYaml,omitempty" xml:"configYaml,omitempty"`
	// 是否仅执行管控预检。true 只返回预检结果，不创建或更新实例；false 受理实际变更，默认 false。
	//
	// example:
	//
	// false
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
	// 并发校验的实例修订号。先调用 GetManagedCollector 取得 collector.revision，再将该值原样传入；修订不匹配时本次修改不会受理。
	//
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"expectedVersion,omitempty" xml:"expectedVersion,omitempty"`
	// 已开启的 OTLP 接收协议集合，可包含 grpc 和 http，分别对应 4317、4318 端口。
	//
	// example:
	//
	// ["grpc", "http"]
	Protocols []*string `json:"protocols,omitempty" xml:"protocols,omitempty" type:"Repeated"`
	// 是否恢复上一版运行配置。true 时不与 collectorVersion、configYaml、protocols 或 tlsSecretRef 的新值同时提交；默认 false。
	//
	// example:
	//
	// false
	RestorePrevious *bool `json:"restorePrevious,omitempty" xml:"restorePrevious,omitempty"`
	// Collector 自监控日志和指标向客户 SLS Project 投递的配置或结果。
	Telemetry *UpdateManagedCollectorRequestTelemetry `json:"telemetry,omitempty" xml:"telemetry,omitempty" type:"Struct"`
	// 已授权的 OTLP 接收端双向 TLS 凭证引用名称。使用平台可解析的引用，不在本参数中提交证书或私钥正文。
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
	// 是否向指定客户 SLS Project 投递 Collector 自监控日志和指标。true 表示开启，false 表示关闭。
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 客户自监控日志和指标的目标 SLS Project 名称。开启投递时使用当前账号下已存在、已授权的 Project。
	//
	// example:
	//
	// collector-telemetry-example
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// 自监控目标 SLS Project 所在的地域 ID；应与指定 Project 的实际地域一致。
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
