// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttacksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentType(v string) *DescribeAttacksRequest
	GetAgentType() *string
	SetApplicationId(v string) *DescribeAttacksRequest
	GetApplicationId() *string
	SetAttackHostId(v string) *DescribeAttacksRequest
	GetAttackHostId() *string
	SetAttackType(v string) *DescribeAttacksRequest
	GetAttackType() *string
	SetAttackUrl(v string) *DescribeAttacksRequest
	GetAttackUrl() *string
	SetEndTimestamp(v int64) *DescribeAttacksRequest
	GetEndTimestamp() *int64
	SetHandleStatus(v int32) *DescribeAttacksRequest
	GetHandleStatus() *int32
	SetHandlerType(v string) *DescribeAttacksRequest
	GetHandlerType() *string
	SetHostname(v string) *DescribeAttacksRequest
	GetHostname() *string
	SetIp(v string) *DescribeAttacksRequest
	GetIp() *string
	SetLang(v string) *DescribeAttacksRequest
	GetLang() *string
	SetPageNumber(v int64) *DescribeAttacksRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeAttacksRequest
	GetPageSize() *int64
	SetPid(v string) *DescribeAttacksRequest
	GetPid() *string
	SetRaspType(v string) *DescribeAttacksRequest
	GetRaspType() *string
	SetRegion(v string) *DescribeAttacksRequest
	GetRegion() *string
	SetRemote(v string) *DescribeAttacksRequest
	GetRemote() *string
	SetSeverity(v string) *DescribeAttacksRequest
	GetSeverity() *string
	SetStartTimestamp(v int64) *DescribeAttacksRequest
	GetStartTimestamp() *int64
	SetUnionId(v string) *DescribeAttacksRequest
	GetUnionId() *string
}

type DescribeAttacksRequest struct {
	// The type of the agent to retrieve. Only sas is supported.
	//
	// example:
	//
	// sas
	AgentType *string `json:"AgentType,omitempty" xml:"AgentType,omitempty"`
	// The application ID.
	//
	// > You can call the [DescribeSasApplications](~~DescribeSasApplications~~) operation to obtain this parameter.
	//
	// example:
	//
	// 67e283ee866f097cf07d****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The ID of the attacked host.
	//
	// example:
	//
	// 127.0.0.1
	AttackHostId *string `json:"AttackHostId,omitempty" xml:"AttackHostId,omitempty"`
	// The attack type. Valid values:
	//
	// - file_read: Arbitrary file read.
	//
	// - sql: SQL injection.
	//
	// - xxe: XML external entity (XXE) injection.
	//
	// - ssrf: Malicious outbound connection.
	//
	// - rce: Command execute.
	//
	// - file: Malicious file read and write.
	//
	// - thread_inject: Thread injection.
	//
	// - file_upload: Malicious file upload.
	//
	// - file_list: Folder traverse.
	//
	// - memory_shell: In-memory webshell injection.
	//
	// - jni: JNI injection.
	//
	// - dns: Malicious DNS query.
	//
	// - reflect: Malicious reflection invoke.
	//
	// - file_delete: Arbitrary file deletion.
	//
	// - jndi: JNDI injection.
	//
	// - read_object: Deserialize sequence attack.
	//
	// - dangerous_protocol: Dangerous protocol usage.
	//
	// - attach: Malicious attach.
	//
	// - expression: Expression injection.
	//
	// - engine: DPI engine injection.
	//
	// - beans: Malicious beans binding.
	//
	// - classloader: Malicious class loading.
	//
	// - jstl: JSTL arbitrary file inclusion.
	//
	// - callable: Callback function execute.
	//
	// - unserialize: Deserialize sequence.
	//
	// - include: Malicious file inclusion.
	//
	// - eval: Arbitrary code execute.
	//
	// example:
	//
	// sql
	AttackType *string `json:"AttackType,omitempty" xml:"AttackType,omitempty"`
	// The request URL.
	//
	// example:
	//
	// http://aliyun.com
	AttackUrl *string `json:"AttackUrl,omitempty" xml:"AttackUrl,omitempty"`
	// The end time. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1737216000000
	EndTimestamp *int64 `json:"EndTimestamp,omitempty" xml:"EndTimestamp,omitempty"`
	// The handling status. Valid values:
	//
	// - 0: Unhandled.
	//
	// - 1: Handled.
	//
	// example:
	//
	// 0
	HandleStatus *int32 `json:"HandleStatus,omitempty" xml:"HandleStatus,omitempty"`
	// The handling method. Valid values:
	//
	// - monitor: Monitor.
	//
	// - block: Block.
	//
	// example:
	//
	// block
	HandlerType *string `json:"HandlerType,omitempty" xml:"HandlerType,omitempty"`
	// The hostname.
	//
	// example:
	//
	// lshm-sec-waf-new-38
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The IP address in the alert event.
	//
	// example:
	//
	// 127.0.0.1
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The language type of the request and response messages. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 4
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The process ID.
	//
	// example:
	//
	// 10359
	Pid *string `json:"Pid,omitempty" xml:"Pid,omitempty"`
	// The application language. Valid values:
	//
	// - java: Java.
	//
	// - php: PHP.
	//
	// example:
	//
	// java
	RaspType *string `json:"RaspType,omitempty" xml:"RaspType,omitempty"`
	// The region. Only cn-hangzhou is supported.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The IP address of the attacker.
	//
	// example:
	//
	// 127.0.0.1
	Remote *string `json:"Remote,omitempty" xml:"Remote,omitempty"`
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
	// high
	Severity *string `json:"Severity,omitempty" xml:"Severity,omitempty"`
	// The start time. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1727281449756
	StartTimestamp *int64 `json:"StartTimestamp,omitempty" xml:"StartTimestamp,omitempty"`
	// The unionId (employee ID) of the creator.
	//
	// example:
	//
	// 2d14556b77cf1bf7c696e010aaa*****
	UnionId *string `json:"UnionId,omitempty" xml:"UnionId,omitempty"`
}

func (s DescribeAttacksRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttacksRequest) GoString() string {
	return s.String()
}

func (s *DescribeAttacksRequest) GetAgentType() *string {
	return s.AgentType
}

func (s *DescribeAttacksRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *DescribeAttacksRequest) GetAttackHostId() *string {
	return s.AttackHostId
}

func (s *DescribeAttacksRequest) GetAttackType() *string {
	return s.AttackType
}

func (s *DescribeAttacksRequest) GetAttackUrl() *string {
	return s.AttackUrl
}

func (s *DescribeAttacksRequest) GetEndTimestamp() *int64 {
	return s.EndTimestamp
}

func (s *DescribeAttacksRequest) GetHandleStatus() *int32 {
	return s.HandleStatus
}

func (s *DescribeAttacksRequest) GetHandlerType() *string {
	return s.HandlerType
}

func (s *DescribeAttacksRequest) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeAttacksRequest) GetIp() *string {
	return s.Ip
}

func (s *DescribeAttacksRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAttacksRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeAttacksRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeAttacksRequest) GetPid() *string {
	return s.Pid
}

func (s *DescribeAttacksRequest) GetRaspType() *string {
	return s.RaspType
}

func (s *DescribeAttacksRequest) GetRegion() *string {
	return s.Region
}

func (s *DescribeAttacksRequest) GetRemote() *string {
	return s.Remote
}

func (s *DescribeAttacksRequest) GetSeverity() *string {
	return s.Severity
}

func (s *DescribeAttacksRequest) GetStartTimestamp() *int64 {
	return s.StartTimestamp
}

func (s *DescribeAttacksRequest) GetUnionId() *string {
	return s.UnionId
}

func (s *DescribeAttacksRequest) SetAgentType(v string) *DescribeAttacksRequest {
	s.AgentType = &v
	return s
}

func (s *DescribeAttacksRequest) SetApplicationId(v string) *DescribeAttacksRequest {
	s.ApplicationId = &v
	return s
}

func (s *DescribeAttacksRequest) SetAttackHostId(v string) *DescribeAttacksRequest {
	s.AttackHostId = &v
	return s
}

func (s *DescribeAttacksRequest) SetAttackType(v string) *DescribeAttacksRequest {
	s.AttackType = &v
	return s
}

func (s *DescribeAttacksRequest) SetAttackUrl(v string) *DescribeAttacksRequest {
	s.AttackUrl = &v
	return s
}

func (s *DescribeAttacksRequest) SetEndTimestamp(v int64) *DescribeAttacksRequest {
	s.EndTimestamp = &v
	return s
}

func (s *DescribeAttacksRequest) SetHandleStatus(v int32) *DescribeAttacksRequest {
	s.HandleStatus = &v
	return s
}

func (s *DescribeAttacksRequest) SetHandlerType(v string) *DescribeAttacksRequest {
	s.HandlerType = &v
	return s
}

func (s *DescribeAttacksRequest) SetHostname(v string) *DescribeAttacksRequest {
	s.Hostname = &v
	return s
}

func (s *DescribeAttacksRequest) SetIp(v string) *DescribeAttacksRequest {
	s.Ip = &v
	return s
}

func (s *DescribeAttacksRequest) SetLang(v string) *DescribeAttacksRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAttacksRequest) SetPageNumber(v int64) *DescribeAttacksRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeAttacksRequest) SetPageSize(v int64) *DescribeAttacksRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAttacksRequest) SetPid(v string) *DescribeAttacksRequest {
	s.Pid = &v
	return s
}

func (s *DescribeAttacksRequest) SetRaspType(v string) *DescribeAttacksRequest {
	s.RaspType = &v
	return s
}

func (s *DescribeAttacksRequest) SetRegion(v string) *DescribeAttacksRequest {
	s.Region = &v
	return s
}

func (s *DescribeAttacksRequest) SetRemote(v string) *DescribeAttacksRequest {
	s.Remote = &v
	return s
}

func (s *DescribeAttacksRequest) SetSeverity(v string) *DescribeAttacksRequest {
	s.Severity = &v
	return s
}

func (s *DescribeAttacksRequest) SetStartTimestamp(v int64) *DescribeAttacksRequest {
	s.StartTimestamp = &v
	return s
}

func (s *DescribeAttacksRequest) SetUnionId(v string) *DescribeAttacksRequest {
	s.UnionId = &v
	return s
}

func (s *DescribeAttacksRequest) Validate() error {
	return dara.Validate(s)
}
