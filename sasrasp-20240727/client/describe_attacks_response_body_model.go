// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttacksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttacks(v []*DescribeAttacksResponseBodyAttacks) *DescribeAttacksResponseBody
	GetAttacks() []*DescribeAttacksResponseBodyAttacks
	SetRequestId(v string) *DescribeAttacksResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeAttacksResponseBody
	GetTotalCount() *int64
}

type DescribeAttacksResponseBody struct {
	// The list of attack data.
	Attacks []*DescribeAttacksResponseBodyAttacks `json:"Attacks,omitempty" xml:"Attacks,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 4E7772EA-1AD0-5583-BA55-A4E7B65F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 289
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeAttacksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttacksResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAttacksResponseBody) GetAttacks() []*DescribeAttacksResponseBodyAttacks {
	return s.Attacks
}

func (s *DescribeAttacksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAttacksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeAttacksResponseBody) SetAttacks(v []*DescribeAttacksResponseBodyAttacks) *DescribeAttacksResponseBody {
	s.Attacks = v
	return s
}

func (s *DescribeAttacksResponseBody) SetRequestId(v string) *DescribeAttacksResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAttacksResponseBody) SetTotalCount(v int64) *DescribeAttacksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeAttacksResponseBody) Validate() error {
	if s.Attacks != nil {
		for _, item := range s.Attacks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAttacksResponseBodyAttacks struct {
	// The application directory.
	//
	// example:
	//
	// /app
	AppDir *string `json:"AppDir,omitempty" xml:"AppDir,omitempty"`
	// The application ID.
	//
	// example:
	//
	// 661dece60bb1
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The application name.
	//
	// example:
	//
	// zhxy
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The virtual device.
	//
	// example:
	//
	// null
	Avd *string `json:"Avd,omitempty" xml:"Avd,omitempty"`
	// The process command line.
	//
	// example:
	//
	// jar
	Cmdline *string `json:"Cmdline,omitempty" xml:"Cmdline,omitempty"`
	// The confidence level.
	//
	// example:
	//
	// high
	Confidence *string `json:"Confidence,omitempty" xml:"Confidence,omitempty"`
	// The detected content.
	//
	// example:
	//
	// {\"Exist\": \"false\"}
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The content length.
	//
	// example:
	//
	// 1024
	ContentLength *int64 `json:"ContentLength,omitempty" xml:"ContentLength,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {\"All\": 12, \"Online\": 9}
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The alert handling status.
	//
	// example:
	//
	// 0
	HandleStatus *int32 `json:"HandleStatus,omitempty" xml:"HandleStatus,omitempty"`
	// The alert handling time.
	//
	// example:
	//
	// 1758607200
	HandleTimestamp *int64 `json:"HandleTimestamp,omitempty" xml:"HandleTimestamp,omitempty"`
	// The header name.
	//
	// example:
	//
	// {\"X-Total-Count\": 1}
	Headers *string `json:"Headers,omitempty" xml:"Headers,omitempty"`
	// The host ID.
	//
	// example:
	//
	// 100.116.60.78
	HostId *string `json:"HostId,omitempty" xml:"HostId,omitempty"`
	// The hostname.
	//
	// example:
	//
	// hostnames
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The list of input parameter items.
	InputParamItemList []*DescribeAttacksResponseBodyAttacksInputParamItemList `json:"InputParamItemList,omitempty" xml:"InputParamItemList,omitempty" type:"Repeated"`
	// The installation method. Valid values:
	//
	// - 1: Static installation.
	//
	// - 2: Dynamic installation.
	//
	// - 3: ACK installation.
	//
	// example:
	//
	// 1
	InstallType *int64 `json:"InstallType,omitempty" xml:"InstallType,omitempty"`
	// The IP address information.
	//
	// example:
	//
	// 47.92.92.85
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The JDK version.
	//
	// example:
	//
	// 1.8.0_342
	Jdk *string `json:"Jdk,omitempty" xml:"Jdk,omitempty"`
	// The language.
	//
	// example:
	//
	// cn
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The language version of the application descriptor.
	//
	// example:
	//
	// 1.0
	LanguageVersion *string `json:"LanguageVersion,omitempty" xml:"LanguageVersion,omitempty"`
	// Indicates whether the attack involves large language model assets.
	LlmAsset *bool `json:"LlmAsset,omitempty" xml:"LlmAsset,omitempty"`
	// The timestamp of the earliest message currently stored in the topic.
	//
	// example:
	//
	// 1727281449756
	MaxTimestamp *int64 `json:"MaxTimestamp,omitempty" xml:"MaxTimestamp,omitempty"`
	// The attack information.
	//
	// example:
	//
	// Reads sensitive files through a dangerous stack
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request method.
	//
	// example:
	//
	// POST
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// The middleware instance ID.
	//
	// example:
	//
	// null
	MiddlewareInstanceId *string `json:"MiddlewareInstanceId,omitempty" xml:"MiddlewareInstanceId,omitempty"`
	// The timestamp of the latest message currently stored in the topic.
	//
	// example:
	//
	// 1727281449756
	MinTimestamp *int64 `json:"MinTimestamp,omitempty" xml:"MinTimestamp,omitempty"`
	// The operating system type of the server.
	//
	// example:
	//
	// linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
	// The system architecture.
	//
	// example:
	//
	// linux
	OsArch *string `json:"OsArch,omitempty" xml:"OsArch,omitempty"`
	// The model name.
	//
	// example:
	//
	// aliyun_V3_5.1
	OsVersion *string `json:"OsVersion,omitempty" xml:"OsVersion,omitempty"`
	// The database information.
	//
	// example:
	//
	// PUBLIC_CLOUD
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The response body.
	//
	// example:
	//
	// 245256
	Payload *string `json:"Payload,omitempty" xml:"Payload,omitempty"`
	// The minimum packet length.
	//
	// example:
	//
	// 100
	PayloadLength *int64 `json:"PayloadLength,omitempty" xml:"PayloadLength,omitempty"`
	// The process.
	//
	// example:
	//
	// 29719
	Pid *string `json:"Pid,omitempty" xml:"Pid,omitempty"`
	// The RASP version.
	//
	// example:
	//
	// php
	RaspVersion *string `json:"RaspVersion,omitempty" xml:"RaspVersion,omitempty"`
	// The geographical information.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The IP address of the attacker.
	//
	// example:
	//
	// 192.168.1.1
	Remote *string `json:"Remote,omitempty" xml:"Remote,omitempty"`
	// The subject alternative name of the certificate.
	//
	// example:
	//
	// [{\"TagKey\": \"acs:rm:rgId\", \"TagValue\": \"rg-aek25bwhtt22cjq\"}]
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The defense status.
	//
	// example:
	//
	// 2
	RuleResult *string `json:"RuleResult,omitempty" xml:"RuleResult,omitempty"`
	// The severity level of the attack. Valid values:
	//
	// - low: Low.
	//
	// - medium: Medium.
	//
	// - high: High.
	//
	// example:
	//
	// low
	Severity *string `json:"Severity,omitempty" xml:"Severity,omitempty"`
	// The list of stack traces.
	Stacktrace []*string `json:"Stacktrace,omitempty" xml:"Stacktrace,omitempty" type:"Repeated"`
	// The latest occurrence time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1724033134746
	Time *string `json:"Time,omitempty" xml:"Time,omitempty"`
	// The timestamp.
	//
	// example:
	//
	// 1712284140
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
	// The attack type.
	//
	// example:
	//
	// exact
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The union ID.
	//
	// example:
	//
	// 23yaet4dg6ek3s7aj
	UnionId *string `json:"UnionId,omitempty" xml:"UnionId,omitempty"`
	// The request URL.
	//
	// example:
	//
	// https://other-general-huadong1.oss-cn-hangzhou.aliyuncs.com/uploadWidget/TaxiInvoice_01.jpeg
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s DescribeAttacksResponseBodyAttacks) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttacksResponseBodyAttacks) GoString() string {
	return s.String()
}

func (s *DescribeAttacksResponseBodyAttacks) GetAppDir() *string {
	return s.AppDir
}

func (s *DescribeAttacksResponseBodyAttacks) GetAppId() *string {
	return s.AppId
}

func (s *DescribeAttacksResponseBodyAttacks) GetAppName() *string {
	return s.AppName
}

func (s *DescribeAttacksResponseBodyAttacks) GetAvd() *string {
	return s.Avd
}

func (s *DescribeAttacksResponseBodyAttacks) GetCmdline() *string {
	return s.Cmdline
}

func (s *DescribeAttacksResponseBodyAttacks) GetConfidence() *string {
	return s.Confidence
}

func (s *DescribeAttacksResponseBodyAttacks) GetContent() *string {
	return s.Content
}

func (s *DescribeAttacksResponseBodyAttacks) GetContentLength() *int64 {
	return s.ContentLength
}

func (s *DescribeAttacksResponseBodyAttacks) GetCount() *int64 {
	return s.Count
}

func (s *DescribeAttacksResponseBodyAttacks) GetData() *string {
	return s.Data
}

func (s *DescribeAttacksResponseBodyAttacks) GetHandleStatus() *int32 {
	return s.HandleStatus
}

func (s *DescribeAttacksResponseBodyAttacks) GetHandleTimestamp() *int64 {
	return s.HandleTimestamp
}

func (s *DescribeAttacksResponseBodyAttacks) GetHeaders() *string {
	return s.Headers
}

func (s *DescribeAttacksResponseBodyAttacks) GetHostId() *string {
	return s.HostId
}

func (s *DescribeAttacksResponseBodyAttacks) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeAttacksResponseBodyAttacks) GetInputParamItemList() []*DescribeAttacksResponseBodyAttacksInputParamItemList {
	return s.InputParamItemList
}

func (s *DescribeAttacksResponseBodyAttacks) GetInstallType() *int64 {
	return s.InstallType
}

func (s *DescribeAttacksResponseBodyAttacks) GetIp() *string {
	return s.Ip
}

func (s *DescribeAttacksResponseBodyAttacks) GetJdk() *string {
	return s.Jdk
}

func (s *DescribeAttacksResponseBodyAttacks) GetLanguage() *string {
	return s.Language
}

func (s *DescribeAttacksResponseBodyAttacks) GetLanguageVersion() *string {
	return s.LanguageVersion
}

func (s *DescribeAttacksResponseBodyAttacks) GetLlmAsset() *bool {
	return s.LlmAsset
}

func (s *DescribeAttacksResponseBodyAttacks) GetMaxTimestamp() *int64 {
	return s.MaxTimestamp
}

func (s *DescribeAttacksResponseBodyAttacks) GetMessage() *string {
	return s.Message
}

func (s *DescribeAttacksResponseBodyAttacks) GetMethod() *string {
	return s.Method
}

func (s *DescribeAttacksResponseBodyAttacks) GetMiddlewareInstanceId() *string {
	return s.MiddlewareInstanceId
}

func (s *DescribeAttacksResponseBodyAttacks) GetMinTimestamp() *int64 {
	return s.MinTimestamp
}

func (s *DescribeAttacksResponseBodyAttacks) GetOs() *string {
	return s.Os
}

func (s *DescribeAttacksResponseBodyAttacks) GetOsArch() *string {
	return s.OsArch
}

func (s *DescribeAttacksResponseBodyAttacks) GetOsVersion() *string {
	return s.OsVersion
}

func (s *DescribeAttacksResponseBodyAttacks) GetParam() *string {
	return s.Param
}

func (s *DescribeAttacksResponseBodyAttacks) GetPayload() *string {
	return s.Payload
}

func (s *DescribeAttacksResponseBodyAttacks) GetPayloadLength() *int64 {
	return s.PayloadLength
}

func (s *DescribeAttacksResponseBodyAttacks) GetPid() *string {
	return s.Pid
}

func (s *DescribeAttacksResponseBodyAttacks) GetRaspVersion() *string {
	return s.RaspVersion
}

func (s *DescribeAttacksResponseBodyAttacks) GetRegion() *string {
	return s.Region
}

func (s *DescribeAttacksResponseBodyAttacks) GetRemote() *string {
	return s.Remote
}

func (s *DescribeAttacksResponseBodyAttacks) GetResult() *string {
	return s.Result
}

func (s *DescribeAttacksResponseBodyAttacks) GetRuleResult() *string {
	return s.RuleResult
}

func (s *DescribeAttacksResponseBodyAttacks) GetSeverity() *string {
	return s.Severity
}

func (s *DescribeAttacksResponseBodyAttacks) GetStacktrace() []*string {
	return s.Stacktrace
}

func (s *DescribeAttacksResponseBodyAttacks) GetTime() *string {
	return s.Time
}

func (s *DescribeAttacksResponseBodyAttacks) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *DescribeAttacksResponseBodyAttacks) GetType() *string {
	return s.Type
}

func (s *DescribeAttacksResponseBodyAttacks) GetUnionId() *string {
	return s.UnionId
}

func (s *DescribeAttacksResponseBodyAttacks) GetUrl() *string {
	return s.Url
}

func (s *DescribeAttacksResponseBodyAttacks) SetAppDir(v string) *DescribeAttacksResponseBodyAttacks {
	s.AppDir = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetAppId(v string) *DescribeAttacksResponseBodyAttacks {
	s.AppId = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetAppName(v string) *DescribeAttacksResponseBodyAttacks {
	s.AppName = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetAvd(v string) *DescribeAttacksResponseBodyAttacks {
	s.Avd = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetCmdline(v string) *DescribeAttacksResponseBodyAttacks {
	s.Cmdline = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetConfidence(v string) *DescribeAttacksResponseBodyAttacks {
	s.Confidence = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetContent(v string) *DescribeAttacksResponseBodyAttacks {
	s.Content = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetContentLength(v int64) *DescribeAttacksResponseBodyAttacks {
	s.ContentLength = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetCount(v int64) *DescribeAttacksResponseBodyAttacks {
	s.Count = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetData(v string) *DescribeAttacksResponseBodyAttacks {
	s.Data = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetHandleStatus(v int32) *DescribeAttacksResponseBodyAttacks {
	s.HandleStatus = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetHandleTimestamp(v int64) *DescribeAttacksResponseBodyAttacks {
	s.HandleTimestamp = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetHeaders(v string) *DescribeAttacksResponseBodyAttacks {
	s.Headers = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetHostId(v string) *DescribeAttacksResponseBodyAttacks {
	s.HostId = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetHostname(v string) *DescribeAttacksResponseBodyAttacks {
	s.Hostname = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetInputParamItemList(v []*DescribeAttacksResponseBodyAttacksInputParamItemList) *DescribeAttacksResponseBodyAttacks {
	s.InputParamItemList = v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetInstallType(v int64) *DescribeAttacksResponseBodyAttacks {
	s.InstallType = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetIp(v string) *DescribeAttacksResponseBodyAttacks {
	s.Ip = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetJdk(v string) *DescribeAttacksResponseBodyAttacks {
	s.Jdk = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetLanguage(v string) *DescribeAttacksResponseBodyAttacks {
	s.Language = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetLanguageVersion(v string) *DescribeAttacksResponseBodyAttacks {
	s.LanguageVersion = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetLlmAsset(v bool) *DescribeAttacksResponseBodyAttacks {
	s.LlmAsset = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetMaxTimestamp(v int64) *DescribeAttacksResponseBodyAttacks {
	s.MaxTimestamp = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetMessage(v string) *DescribeAttacksResponseBodyAttacks {
	s.Message = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetMethod(v string) *DescribeAttacksResponseBodyAttacks {
	s.Method = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetMiddlewareInstanceId(v string) *DescribeAttacksResponseBodyAttacks {
	s.MiddlewareInstanceId = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetMinTimestamp(v int64) *DescribeAttacksResponseBodyAttacks {
	s.MinTimestamp = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetOs(v string) *DescribeAttacksResponseBodyAttacks {
	s.Os = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetOsArch(v string) *DescribeAttacksResponseBodyAttacks {
	s.OsArch = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetOsVersion(v string) *DescribeAttacksResponseBodyAttacks {
	s.OsVersion = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetParam(v string) *DescribeAttacksResponseBodyAttacks {
	s.Param = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetPayload(v string) *DescribeAttacksResponseBodyAttacks {
	s.Payload = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetPayloadLength(v int64) *DescribeAttacksResponseBodyAttacks {
	s.PayloadLength = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetPid(v string) *DescribeAttacksResponseBodyAttacks {
	s.Pid = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetRaspVersion(v string) *DescribeAttacksResponseBodyAttacks {
	s.RaspVersion = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetRegion(v string) *DescribeAttacksResponseBodyAttacks {
	s.Region = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetRemote(v string) *DescribeAttacksResponseBodyAttacks {
	s.Remote = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetResult(v string) *DescribeAttacksResponseBodyAttacks {
	s.Result = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetRuleResult(v string) *DescribeAttacksResponseBodyAttacks {
	s.RuleResult = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetSeverity(v string) *DescribeAttacksResponseBodyAttacks {
	s.Severity = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetStacktrace(v []*string) *DescribeAttacksResponseBodyAttacks {
	s.Stacktrace = v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetTime(v string) *DescribeAttacksResponseBodyAttacks {
	s.Time = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetTimestamp(v int64) *DescribeAttacksResponseBodyAttacks {
	s.Timestamp = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetType(v string) *DescribeAttacksResponseBodyAttacks {
	s.Type = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetUnionId(v string) *DescribeAttacksResponseBodyAttacks {
	s.UnionId = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) SetUrl(v string) *DescribeAttacksResponseBodyAttacks {
	s.Url = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacks) Validate() error {
	if s.InputParamItemList != nil {
		for _, item := range s.InputParamItemList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAttacksResponseBodyAttacksInputParamItemList struct {
	// The processed key.
	//
	// example:
	//
	// 4E7772EA-1AD0-5583-BA55-A4****
	ProcessedKey *string `json:"ProcessedKey,omitempty" xml:"ProcessedKey,omitempty"`
	// The original key.
	//
	// example:
	//
	// 4E7772EA-1AD0-5583-BA55-A4****
	RawKey *string `json:"RawKey,omitempty" xml:"RawKey,omitempty"`
	// The value.
	//
	// example:
	//
	// 10.101.9.189
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeAttacksResponseBodyAttacksInputParamItemList) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttacksResponseBodyAttacksInputParamItemList) GoString() string {
	return s.String()
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) GetProcessedKey() *string {
	return s.ProcessedKey
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) GetRawKey() *string {
	return s.RawKey
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) GetValue() *string {
	return s.Value
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) SetProcessedKey(v string) *DescribeAttacksResponseBodyAttacksInputParamItemList {
	s.ProcessedKey = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) SetRawKey(v string) *DescribeAttacksResponseBodyAttacksInputParamItemList {
	s.RawKey = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) SetValue(v string) *DescribeAttacksResponseBodyAttacksInputParamItemList {
	s.Value = &v
	return s
}

func (s *DescribeAttacksResponseBodyAttacksInputParamItemList) Validate() error {
	return dara.Validate(s)
}
