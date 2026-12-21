// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasApplicationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApplications(v []*DescribeSasApplicationsResponseBodyApplications) *DescribeSasApplicationsResponseBody
	GetApplications() []*DescribeSasApplicationsResponseBodyApplications
	SetMaxResults(v int32) *DescribeSasApplicationsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSasApplicationsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *DescribeSasApplicationsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeSasApplicationsResponseBody
	GetTotalCount() *int64
}

type DescribeSasApplicationsResponseBody struct {
	// The application information.
	Applications []*DescribeSasApplicationsResponseBodyApplications `json:"Applications,omitempty" xml:"Applications,omitempty" type:"Repeated"`
	// This parameter is not returned currently.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// This parameter is not returned currently.
	//
	// example:
	//
	// null
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique request ID.
	//
	// example:
	//
	// 50F8D79E-DE60-533E-892A-96D6C633D114
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of application groups that meet the query conditions. If a sort field is specified, TotalCount still returns the total number of matched application groups.
	//
	// example:
	//
	// 39
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSasApplicationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasApplicationsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasApplicationsResponseBody) GetApplications() []*DescribeSasApplicationsResponseBodyApplications {
	return s.Applications
}

func (s *DescribeSasApplicationsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSasApplicationsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSasApplicationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasApplicationsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSasApplicationsResponseBody) SetApplications(v []*DescribeSasApplicationsResponseBodyApplications) *DescribeSasApplicationsResponseBody {
	s.Applications = v
	return s
}

func (s *DescribeSasApplicationsResponseBody) SetMaxResults(v int32) *DescribeSasApplicationsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *DescribeSasApplicationsResponseBody) SetNextToken(v string) *DescribeSasApplicationsResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeSasApplicationsResponseBody) SetRequestId(v string) *DescribeSasApplicationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasApplicationsResponseBody) SetTotalCount(v int64) *DescribeSasApplicationsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSasApplicationsResponseBody) Validate() error {
	if s.Applications != nil {
		for _, item := range s.Applications {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSasApplicationsResponseBodyApplications struct {
	// The application configuration.
	ApplicationConfig *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig `json:"ApplicationConfig,omitempty" xml:"ApplicationConfig,omitempty" type:"Struct"`
	// The application ID.
	//
	// example:
	//
	// 67e280fb866f097cf07d****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The name of the application group.
	//
	// example:
	//
	// PAIMON
	ApplicationName *string `json:"ApplicationName,omitempty" xml:"ApplicationName,omitempty"`
	// The remark.
	//
	// example:
	//
	// PHP application protection
	ApplicationNote *string `json:"ApplicationNote,omitempty" xml:"ApplicationNote,omitempty"`
	// The application language.
	//
	// example:
	//
	// java
	RaspType *string `json:"RaspType,omitempty" xml:"RaspType,omitempty"`
}

func (s DescribeSasApplicationsResponseBodyApplications) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasApplicationsResponseBodyApplications) GoString() string {
	return s.String()
}

func (s *DescribeSasApplicationsResponseBodyApplications) GetApplicationConfig() *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	return s.ApplicationConfig
}

func (s *DescribeSasApplicationsResponseBodyApplications) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *DescribeSasApplicationsResponseBodyApplications) GetApplicationName() *string {
	return s.ApplicationName
}

func (s *DescribeSasApplicationsResponseBodyApplications) GetApplicationNote() *string {
	return s.ApplicationNote
}

func (s *DescribeSasApplicationsResponseBodyApplications) GetRaspType() *string {
	return s.RaspType
}

func (s *DescribeSasApplicationsResponseBodyApplications) SetApplicationConfig(v *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) *DescribeSasApplicationsResponseBodyApplications {
	s.ApplicationConfig = v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplications) SetApplicationId(v string) *DescribeSasApplicationsResponseBodyApplications {
	s.ApplicationId = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplications) SetApplicationName(v string) *DescribeSasApplicationsResponseBodyApplications {
	s.ApplicationName = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplications) SetApplicationNote(v string) *DescribeSasApplicationsResponseBodyApplications {
	s.ApplicationNote = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplications) SetRaspType(v string) *DescribeSasApplicationsResponseBodyApplications {
	s.RaspType = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplications) Validate() error {
	if s.ApplicationConfig != nil {
		if err := s.ApplicationConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSasApplicationsResponseBodyApplicationsApplicationConfig struct {
	// The detection timeout period. Unit: milliseconds.
	//
	// example:
	//
	// 300
	CheckTimeout *int64 `json:"CheckTimeout,omitempty" xml:"CheckTimeout,omitempty"`
	// The check types.
	CheckTypes []*string `json:"CheckTypes,omitempty" xml:"CheckTypes,omitempty" type:"Repeated"`
	// Specifies whether to disable in-memory webshell detection. This parameter applies only to Java applications. Valid values:
	//
	// - true: Disable detection.
	//
	// - false: Enable detection.
	//
	// example:
	//
	// true
	CloseMem *bool `json:"CloseMem,omitempty" xml:"CloseMem,omitempty"`
	// Specifies whether to disable in-memory webshell detection. This parameter applies only to Java applications. Valid values:
	//
	// - true: Disable detection.
	//
	// - false: Enable detection.
	//
	// example:
	//
	// false
	CloseMemEnable *string `json:"CloseMemEnable,omitempty" xml:"CloseMemEnable,omitempty"`
	// Specifies whether to disable weakness detection. This parameter applies only to Java application groups. Valid values:
	//
	// - true: Disable detection.
	//
	// - false: Enable detection.
	//
	// example:
	//
	// true
	CloseWeak *bool `json:"CloseWeak,omitempty" xml:"CloseWeak,omitempty"`
	// Specifies whether to disable weakness detection. This parameter applies only to Java application groups. Valid values:
	//
	// - true: Disable detection.
	//
	// - false: Enable detection.
	//
	// example:
	//
	// false
	CloseWeakEnable *string `json:"CloseWeakEnable,omitempty" xml:"CloseWeakEnable,omitempty"`
	// The method used to determine the source IP address. A value of default indicates that the default request header configuration is used.
	//
	// example:
	//
	// default
	CustomHeader *string `json:"CustomHeader,omitempty" xml:"CustomHeader,omitempty"`
	// Specifies whether to enable the Java RASP probe to detect the Dubbo protocol. This parameter applies only to Java applications. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	DubboEnable *bool `json:"DubboEnable,omitempty" xml:"DubboEnable,omitempty"`
	// The maximum CPU usage ratio in the host or container environment.
	//
	// example:
	//
	// 95
	MonitorCpuMax *int64 `json:"MonitorCpuMax,omitempty" xml:"MonitorCpuMax,omitempty"`
	// The runtime circuit breaking configuration switch. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	MonitorEnable *bool `json:"MonitorEnable,omitempty" xml:"MonitorEnable,omitempty"`
	// The lower limit of the remaining JVM heap memory that triggers runtime circuit breaking. Unit: MB.
	//
	// example:
	//
	// 100
	MonitorJvmMemoryAvailableMin *int64 `json:"MonitorJvmMemoryAvailableMin,omitempty" xml:"MonitorJvmMemoryAvailableMin,omitempty"`
	// The maximum percentage of JVM memory usage to monitor. The value is an integer percentage. For example, 95 indicates 95%.
	//
	// example:
	//
	// 98
	MonitorJvmMemoryPercentMax *int64 `json:"MonitorJvmMemoryPercentMax,omitempty" xml:"MonitorJvmMemoryPercentMax,omitempty"`
	// The PHP multipart hardening switch. This parameter applies only to PHP application groups. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	MultipartHardening *bool `json:"MultipartHardening,omitempty" xml:"MultipartHardening,omitempty"`
	// The protection pattern. Valid values:
	//
	// - monitor: Monitoring.
	//
	// - block: Blocking.
	//
	// example:
	//
	// block
	ProtectionMode *string `json:"ProtectionMode,omitempty" xml:"ProtectionMode,omitempty"`
	// The protection status. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	ProtectionSwitch *bool `json:"ProtectionSwitch,omitempty" xml:"ProtectionSwitch,omitempty"`
	// The ID of the mitigation policies group.
	//
	// example:
	//
	// 65792b190befc52f9e3b****
	RuleGroupId *string `json:"RuleGroupId,omitempty" xml:"RuleGroupId,omitempty"`
	// The URL request timeout period. Unit: milliseconds. Default value: 200.
	//
	// example:
	//
	// 200
	URLCheckTimeout *int64 `json:"URLCheckTimeout,omitempty" xml:"URLCheckTimeout,omitempty"`
	// The intelligent whitelisting switch. After this feature is enabled, the large language model can automatically generate intelligent whitelists for alerts generated by the application group to assist in protection. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	WhitelistAISwitch *bool `json:"WhitelistAISwitch,omitempty" xml:"WhitelistAISwitch,omitempty"`
}

func (s DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GoString() string {
	return s.String()
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCheckTimeout() *int64 {
	return s.CheckTimeout
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCheckTypes() []*string {
	return s.CheckTypes
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCloseMem() *bool {
	return s.CloseMem
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCloseMemEnable() *string {
	return s.CloseMemEnable
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCloseWeak() *bool {
	return s.CloseWeak
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCloseWeakEnable() *string {
	return s.CloseWeakEnable
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetCustomHeader() *string {
	return s.CustomHeader
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetDubboEnable() *bool {
	return s.DubboEnable
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetMonitorCpuMax() *int64 {
	return s.MonitorCpuMax
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetMonitorEnable() *bool {
	return s.MonitorEnable
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetMonitorJvmMemoryAvailableMin() *int64 {
	return s.MonitorJvmMemoryAvailableMin
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetMonitorJvmMemoryPercentMax() *int64 {
	return s.MonitorJvmMemoryPercentMax
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetMultipartHardening() *bool {
	return s.MultipartHardening
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetProtectionMode() *string {
	return s.ProtectionMode
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetProtectionSwitch() *bool {
	return s.ProtectionSwitch
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetRuleGroupId() *string {
	return s.RuleGroupId
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetURLCheckTimeout() *int64 {
	return s.URLCheckTimeout
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) GetWhitelistAISwitch() *bool {
	return s.WhitelistAISwitch
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCheckTimeout(v int64) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CheckTimeout = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCheckTypes(v []*string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CheckTypes = v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCloseMem(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CloseMem = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCloseMemEnable(v string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CloseMemEnable = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCloseWeak(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CloseWeak = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCloseWeakEnable(v string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CloseWeakEnable = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetCustomHeader(v string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.CustomHeader = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetDubboEnable(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.DubboEnable = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetMonitorCpuMax(v int64) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.MonitorCpuMax = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetMonitorEnable(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.MonitorEnable = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetMonitorJvmMemoryAvailableMin(v int64) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.MonitorJvmMemoryAvailableMin = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetMonitorJvmMemoryPercentMax(v int64) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.MonitorJvmMemoryPercentMax = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetMultipartHardening(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.MultipartHardening = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetProtectionMode(v string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.ProtectionMode = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetProtectionSwitch(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.ProtectionSwitch = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetRuleGroupId(v string) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.RuleGroupId = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetURLCheckTimeout(v int64) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.URLCheckTimeout = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) SetWhitelistAISwitch(v bool) *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig {
	s.WhitelistAISwitch = &v
	return s
}

func (s *DescribeSasApplicationsResponseBodyApplicationsApplicationConfig) Validate() error {
	return dara.Validate(s)
}
