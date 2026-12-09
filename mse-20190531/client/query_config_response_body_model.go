// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *QueryConfigResponseBody
	GetCode() *int32
	SetData(v *QueryConfigResponseBodyData) *QueryConfigResponseBody
	GetData() *QueryConfigResponseBodyData
	SetHttpStatusCode(v int32) *QueryConfigResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *QueryConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryConfigResponseBody
	GetSuccess() *bool
}

type QueryConfigResponseBody struct {
	// The result code.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The data overview.
	Data *QueryConfigResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// Request processed successfully
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8BD1E58D-0755-42AC-A599-E6B55112EC53
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The request result. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryConfigResponseBody) GoString() string {
	return s.String()
}

func (s *QueryConfigResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *QueryConfigResponseBody) GetData() *QueryConfigResponseBodyData {
	return s.Data
}

func (s *QueryConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *QueryConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryConfigResponseBody) SetCode(v int32) *QueryConfigResponseBody {
	s.Code = &v
	return s
}

func (s *QueryConfigResponseBody) SetData(v *QueryConfigResponseBodyData) *QueryConfigResponseBody {
	s.Data = v
	return s
}

func (s *QueryConfigResponseBody) SetHttpStatusCode(v int32) *QueryConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *QueryConfigResponseBody) SetMessage(v string) *QueryConfigResponseBody {
	s.Message = &v
	return s
}

func (s *QueryConfigResponseBody) SetRequestId(v string) *QueryConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryConfigResponseBody) SetSuccess(v bool) *QueryConfigResponseBody {
	s.Success = &v
	return s
}

func (s *QueryConfigResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryConfigResponseBodyData struct {
	// The ZooKeeper SASL forced authentication switch.
	//
	// example:
	//
	// true
	AuthEnabled *bool `json:"AuthEnabled,omitempty" xml:"AuthEnabled,omitempty"`
	// The reserved field.
	//
	// example:
	//
	// none
	AutopurgePurgeInterval *string `json:"AutopurgePurgeInterval,omitempty" xml:"AutopurgePurgeInterval,omitempty"`
	// The reserved field.
	//
	// example:
	//
	// none
	AutopurgeSnapRetainCount *string `json:"AutopurgeSnapRetainCount,omitempty" xml:"AutopurgeSnapRetainCount,omitempty"`
	// The cluster name.
	//
	// example:
	//
	// name
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The Nacos configuration. Specifies whether RAM authentication is enabled for the configuration center. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	ConfigAuthEnabled *bool `json:"ConfigAuthEnabled,omitempty" xml:"ConfigAuthEnabled,omitempty"`
	// The Nacos configuration. Specifies whether the configuration center of the current cluster supports Resource Access Management (RAM) authentication. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	ConfigAuthSupported *bool `json:"ConfigAuthSupported,omitempty" xml:"ConfigAuthSupported,omitempty"`
	// The maximum content size for a single configuration, in KB.
	//
	// example:
	//
	// 100
	ConfigContentLimit *int64 `json:"ConfigContentLimit,omitempty" xml:"ConfigContentLimit,omitempty"`
	// The Nacos configuration. Specifies whether configuration encryption is enabled in the configuration center of the current cluster. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	ConfigSecretEnabled *bool `json:"ConfigSecretEnabled,omitempty" xml:"ConfigSecretEnabled,omitempty"`
	// The Nacos configuration. Specifies whether the current cluster supports configuration encryption in the configuration center. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	ConfigSecretSupported *bool `json:"ConfigSecretSupported,omitempty" xml:"ConfigSecretSupported,omitempty"`
	// Specifies whether the Nacos open source console is enabled.
	//
	// example:
	//
	// true
	ConsoleUIEnabled *bool `json:"ConsoleUIEnabled,omitempty" xml:"ConsoleUIEnabled,omitempty"`
	// Specifies whether four-letter-word commands are enabled.
	//
	// example:
	//
	// true
	Enable4lw *bool `json:"Enable4lw,omitempty" xml:"Enable4lw,omitempty"`
	// Specifies whether to open port 8761 for Eureka protocol access. If this port is closed, applications cannot use the Eureka protocol for service registration and discovery.
	//
	// example:
	//
	// true
	EurekaSupported *bool `json:"EurekaSupported,omitempty" xml:"EurekaSupported,omitempty"`
	// The ZooKeeper parameter. Specifies whether TTL configuration is enabled.
	//
	// example:
	//
	// true
	ExtendedTypesEnable *bool `json:"ExtendedTypesEnable,omitempty" xml:"ExtendedTypesEnable,omitempty"`
	// The ZooKeeper configuration. The maximum connection time for the instance, in seconds.
	//
	// example:
	//
	// 100
	InitLimit *string `json:"InitLimit,omitempty" xml:"InitLimit,omitempty"`
	// The ZooKeeper configuration. The maximum amount of data for each node, in bytes.
	//
	// example:
	//
	// 1
	JuteMaxbuffer *string `json:"JuteMaxbuffer,omitempty" xml:"JuteMaxbuffer,omitempty"`
	// The reserved field.
	//
	// example:
	//
	// none
	JvmFlagsCustom *string `json:"JvmFlagsCustom,omitempty" xml:"JvmFlagsCustom,omitempty"`
	// The Nacos configuration. Specifies whether MCP is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	MCPEnabled *bool `json:"MCPEnabled,omitempty" xml:"MCPEnabled,omitempty"`
	// The Nacos configuration. Specifies whether MCP is supported. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	MCPSupported *bool `json:"MCPSupported,omitempty" xml:"MCPSupported,omitempty"`
	// The ZooKeeper configuration. The maximum number of connections between a single client and a single server. If this parameter is set to 0, no limit is imposed.
	//
	// example:
	//
	// 0
	MaxClientCnxns *string `json:"MaxClientCnxns,omitempty" xml:"MaxClientCnxns,omitempty"`
	// The ZooKeeper configuration. The maximum timeout period.
	//
	// example:
	//
	// -1
	MaxSessionTimeout *string `json:"MaxSessionTimeout,omitempty" xml:"MaxSessionTimeout,omitempty"`
	// The ZooKeeper configuration. The minimum timeout period.
	//
	// example:
	//
	// -1
	MinSessionTimeout *string `json:"MinSessionTimeout,omitempty" xml:"MinSessionTimeout,omitempty"`
	// The Nacos runtime configuration.
	NacosRunningEnv *QueryConfigResponseBodyDataNacosRunningEnv `json:"NacosRunningEnv,omitempty" xml:"NacosRunningEnv,omitempty" type:"Struct"`
	// The Nacos configuration. Specifies whether RAM authentication is enabled for the registry center. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	NamingAuthEnabled *bool `json:"NamingAuthEnabled,omitempty" xml:"NamingAuthEnabled,omitempty"`
	// The Nacos configuration. Specifies whether the current cluster supports RAM authentication for services. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	NamingAuthSupported *bool `json:"NamingAuthSupported,omitempty" xml:"NamingAuthSupported,omitempty"`
	// The Nacos configuration. Specifies whether the current cluster supports service creation. Valid values:
	//
	// - true: Supported.
	//
	// - false: Not supported.
	//
	// example:
	//
	// true
	NamingCreateServiceSupported *bool `json:"NamingCreateServiceSupported,omitempty" xml:"NamingCreateServiceSupported,omitempty"`
	// The ZooKeeper configuration. Specifies whether super permissions are enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	OpenSuperAcl *bool `json:"OpenSuperAcl,omitempty" xml:"OpenSuperAcl,omitempty"`
	// The user password. This value is displayed when OpenSuperAcl is set to true.
	//
	// example:
	//
	// password
	PassWord *string `json:"PassWord,omitempty" xml:"PassWord,omitempty"`
	// Specifies whether the Prometheus service discovery protocol is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	PrometheusSdProtocolEnabled *string `json:"PrometheusSdProtocolEnabled,omitempty" xml:"PrometheusSdProtocolEnabled,omitempty"`
	// Specifies whether the current cluster has been restarted and the new configuration is applied. Valid values:
	//
	// - true: The restart succeeded.
	//
	// - false: The restart failed.
	//
	// example:
	//
	// true
	RestartFlag *bool `json:"RestartFlag,omitempty" xml:"RestartFlag,omitempty"`
	// The ZooKeeper configuration. The frequency of generating snapshots.
	//
	// example:
	//
	// 100000
	SnapshotCount *string `json:"SnapshotCount,omitempty" xml:"SnapshotCount,omitempty"`
	// The ZooKeeper configuration. The connection timeout period for the instance, in seconds.
	//
	// example:
	//
	// 10
	SyncLimit *string `json:"SyncLimit,omitempty" xml:"SyncLimit,omitempty"`
	// MSE Nacos supports TLS encryption in transit starting from version 2.1.2.1. You must upgrade nacos-client to version 2.2.1 or later. After TLS is enabled, performance decreases by about 10%. Evaluate the system capacity properly. For operation guidelines, refer to Nacos TLS encryption in transit.
	//
	// example:
	//
	// true
	TLSEnabled *bool `json:"TLSEnabled,omitempty" xml:"TLSEnabled,omitempty"`
	// The ZooKeeper configuration. A time unit in the engine. The default value is 2000 milliseconds.
	//
	// example:
	//
	// 2000
	TickTime *string `json:"TickTime,omitempty" xml:"TickTime,omitempty"`
	// The username. This value is displayed when OpenSuperAcl is set to true.
	//
	// example:
	//
	// name
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s QueryConfigResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryConfigResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryConfigResponseBodyData) GetAuthEnabled() *bool {
	return s.AuthEnabled
}

func (s *QueryConfigResponseBodyData) GetAutopurgePurgeInterval() *string {
	return s.AutopurgePurgeInterval
}

func (s *QueryConfigResponseBodyData) GetAutopurgeSnapRetainCount() *string {
	return s.AutopurgeSnapRetainCount
}

func (s *QueryConfigResponseBodyData) GetClusterName() *string {
	return s.ClusterName
}

func (s *QueryConfigResponseBodyData) GetConfigAuthEnabled() *bool {
	return s.ConfigAuthEnabled
}

func (s *QueryConfigResponseBodyData) GetConfigAuthSupported() *bool {
	return s.ConfigAuthSupported
}

func (s *QueryConfigResponseBodyData) GetConfigContentLimit() *int64 {
	return s.ConfigContentLimit
}

func (s *QueryConfigResponseBodyData) GetConfigSecretEnabled() *bool {
	return s.ConfigSecretEnabled
}

func (s *QueryConfigResponseBodyData) GetConfigSecretSupported() *bool {
	return s.ConfigSecretSupported
}

func (s *QueryConfigResponseBodyData) GetConsoleUIEnabled() *bool {
	return s.ConsoleUIEnabled
}

func (s *QueryConfigResponseBodyData) GetEnable4lw() *bool {
	return s.Enable4lw
}

func (s *QueryConfigResponseBodyData) GetEurekaSupported() *bool {
	return s.EurekaSupported
}

func (s *QueryConfigResponseBodyData) GetExtendedTypesEnable() *bool {
	return s.ExtendedTypesEnable
}

func (s *QueryConfigResponseBodyData) GetInitLimit() *string {
	return s.InitLimit
}

func (s *QueryConfigResponseBodyData) GetJuteMaxbuffer() *string {
	return s.JuteMaxbuffer
}

func (s *QueryConfigResponseBodyData) GetJvmFlagsCustom() *string {
	return s.JvmFlagsCustom
}

func (s *QueryConfigResponseBodyData) GetMCPEnabled() *bool {
	return s.MCPEnabled
}

func (s *QueryConfigResponseBodyData) GetMCPSupported() *bool {
	return s.MCPSupported
}

func (s *QueryConfigResponseBodyData) GetMaxClientCnxns() *string {
	return s.MaxClientCnxns
}

func (s *QueryConfigResponseBodyData) GetMaxSessionTimeout() *string {
	return s.MaxSessionTimeout
}

func (s *QueryConfigResponseBodyData) GetMinSessionTimeout() *string {
	return s.MinSessionTimeout
}

func (s *QueryConfigResponseBodyData) GetNacosRunningEnv() *QueryConfigResponseBodyDataNacosRunningEnv {
	return s.NacosRunningEnv
}

func (s *QueryConfigResponseBodyData) GetNamingAuthEnabled() *bool {
	return s.NamingAuthEnabled
}

func (s *QueryConfigResponseBodyData) GetNamingAuthSupported() *bool {
	return s.NamingAuthSupported
}

func (s *QueryConfigResponseBodyData) GetNamingCreateServiceSupported() *bool {
	return s.NamingCreateServiceSupported
}

func (s *QueryConfigResponseBodyData) GetOpenSuperAcl() *bool {
	return s.OpenSuperAcl
}

func (s *QueryConfigResponseBodyData) GetPassWord() *string {
	return s.PassWord
}

func (s *QueryConfigResponseBodyData) GetPrometheusSdProtocolEnabled() *string {
	return s.PrometheusSdProtocolEnabled
}

func (s *QueryConfigResponseBodyData) GetRestartFlag() *bool {
	return s.RestartFlag
}

func (s *QueryConfigResponseBodyData) GetSnapshotCount() *string {
	return s.SnapshotCount
}

func (s *QueryConfigResponseBodyData) GetSyncLimit() *string {
	return s.SyncLimit
}

func (s *QueryConfigResponseBodyData) GetTLSEnabled() *bool {
	return s.TLSEnabled
}

func (s *QueryConfigResponseBodyData) GetTickTime() *string {
	return s.TickTime
}

func (s *QueryConfigResponseBodyData) GetUserName() *string {
	return s.UserName
}

func (s *QueryConfigResponseBodyData) SetAuthEnabled(v bool) *QueryConfigResponseBodyData {
	s.AuthEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetAutopurgePurgeInterval(v string) *QueryConfigResponseBodyData {
	s.AutopurgePurgeInterval = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetAutopurgeSnapRetainCount(v string) *QueryConfigResponseBodyData {
	s.AutopurgeSnapRetainCount = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetClusterName(v string) *QueryConfigResponseBodyData {
	s.ClusterName = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConfigAuthEnabled(v bool) *QueryConfigResponseBodyData {
	s.ConfigAuthEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConfigAuthSupported(v bool) *QueryConfigResponseBodyData {
	s.ConfigAuthSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConfigContentLimit(v int64) *QueryConfigResponseBodyData {
	s.ConfigContentLimit = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConfigSecretEnabled(v bool) *QueryConfigResponseBodyData {
	s.ConfigSecretEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConfigSecretSupported(v bool) *QueryConfigResponseBodyData {
	s.ConfigSecretSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetConsoleUIEnabled(v bool) *QueryConfigResponseBodyData {
	s.ConsoleUIEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetEnable4lw(v bool) *QueryConfigResponseBodyData {
	s.Enable4lw = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetEurekaSupported(v bool) *QueryConfigResponseBodyData {
	s.EurekaSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetExtendedTypesEnable(v bool) *QueryConfigResponseBodyData {
	s.ExtendedTypesEnable = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetInitLimit(v string) *QueryConfigResponseBodyData {
	s.InitLimit = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetJuteMaxbuffer(v string) *QueryConfigResponseBodyData {
	s.JuteMaxbuffer = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetJvmFlagsCustom(v string) *QueryConfigResponseBodyData {
	s.JvmFlagsCustom = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetMCPEnabled(v bool) *QueryConfigResponseBodyData {
	s.MCPEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetMCPSupported(v bool) *QueryConfigResponseBodyData {
	s.MCPSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetMaxClientCnxns(v string) *QueryConfigResponseBodyData {
	s.MaxClientCnxns = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetMaxSessionTimeout(v string) *QueryConfigResponseBodyData {
	s.MaxSessionTimeout = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetMinSessionTimeout(v string) *QueryConfigResponseBodyData {
	s.MinSessionTimeout = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetNacosRunningEnv(v *QueryConfigResponseBodyDataNacosRunningEnv) *QueryConfigResponseBodyData {
	s.NacosRunningEnv = v
	return s
}

func (s *QueryConfigResponseBodyData) SetNamingAuthEnabled(v bool) *QueryConfigResponseBodyData {
	s.NamingAuthEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetNamingAuthSupported(v bool) *QueryConfigResponseBodyData {
	s.NamingAuthSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetNamingCreateServiceSupported(v bool) *QueryConfigResponseBodyData {
	s.NamingCreateServiceSupported = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetOpenSuperAcl(v bool) *QueryConfigResponseBodyData {
	s.OpenSuperAcl = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetPassWord(v string) *QueryConfigResponseBodyData {
	s.PassWord = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetPrometheusSdProtocolEnabled(v string) *QueryConfigResponseBodyData {
	s.PrometheusSdProtocolEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetRestartFlag(v bool) *QueryConfigResponseBodyData {
	s.RestartFlag = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetSnapshotCount(v string) *QueryConfigResponseBodyData {
	s.SnapshotCount = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetSyncLimit(v string) *QueryConfigResponseBodyData {
	s.SyncLimit = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetTLSEnabled(v bool) *QueryConfigResponseBodyData {
	s.TLSEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetTickTime(v string) *QueryConfigResponseBodyData {
	s.TickTime = &v
	return s
}

func (s *QueryConfigResponseBodyData) SetUserName(v string) *QueryConfigResponseBodyData {
	s.UserName = &v
	return s
}

func (s *QueryConfigResponseBodyData) Validate() error {
	if s.NacosRunningEnv != nil {
		if err := s.NacosRunningEnv.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryConfigResponseBodyDataNacosRunningEnv struct {
	// Specifies whether empty push protection is enabled.
	//
	// example:
	//
	// true
	EmptyProtect *bool `json:"emptyProtect,omitempty" xml:"emptyProtect,omitempty"`
	// Specifies whether Nacos security protection is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	FenceEnabled *bool `json:"fenceEnabled,omitempty" xml:"fenceEnabled,omitempty"`
	// The Nacos security protection policy.
	FencePolicy *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy `json:"fencePolicy,omitempty" xml:"fencePolicy,omitempty" type:"Struct"`
	// Specifies whether Nacos canary authentication is enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	GrayAuth *string `json:"grayAuth,omitempty" xml:"grayAuth,omitempty"`
}

func (s QueryConfigResponseBodyDataNacosRunningEnv) String() string {
	return dara.Prettify(s)
}

func (s QueryConfigResponseBodyDataNacosRunningEnv) GoString() string {
	return s.String()
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) GetEmptyProtect() *bool {
	return s.EmptyProtect
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) GetFenceEnabled() *bool {
	return s.FenceEnabled
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) GetFencePolicy() *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy {
	return s.FencePolicy
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) GetGrayAuth() *string {
	return s.GrayAuth
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) SetEmptyProtect(v bool) *QueryConfigResponseBodyDataNacosRunningEnv {
	s.EmptyProtect = &v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) SetFenceEnabled(v bool) *QueryConfigResponseBodyDataNacosRunningEnv {
	s.FenceEnabled = &v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) SetFencePolicy(v *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) *QueryConfigResponseBodyDataNacosRunningEnv {
	s.FencePolicy = v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) SetGrayAuth(v string) *QueryConfigResponseBodyDataNacosRunningEnv {
	s.GrayAuth = &v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnv) Validate() error {
	if s.FencePolicy != nil {
		if err := s.FencePolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryConfigResponseBodyDataNacosRunningEnvFencePolicy struct {
	// The list of modules for which security protection is enabled.
	EnabledModules []*string `json:"enabledModules,omitempty" xml:"enabledModules,omitempty" type:"Repeated"`
	// The interception policy mapping for security protection.
	InterceptPolicy map[string]*string `json:"interceptPolicy,omitempty" xml:"interceptPolicy,omitempty"`
	// The service name for security protection.
	//
	// example:
	//
	// query_security_check
	ServiceName *string `json:"serviceName,omitempty" xml:"serviceName,omitempty"`
}

func (s QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) String() string {
	return dara.Prettify(s)
}

func (s QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) GoString() string {
	return s.String()
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) GetEnabledModules() []*string {
	return s.EnabledModules
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) GetInterceptPolicy() map[string]*string {
	return s.InterceptPolicy
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) GetServiceName() *string {
	return s.ServiceName
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) SetEnabledModules(v []*string) *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy {
	s.EnabledModules = v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) SetInterceptPolicy(v map[string]*string) *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy {
	s.InterceptPolicy = v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) SetServiceName(v string) *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy {
	s.ServiceName = &v
	return s
}

func (s *QueryConfigResponseBodyDataNacosRunningEnvFencePolicy) Validate() error {
	return dara.Validate(s)
}
