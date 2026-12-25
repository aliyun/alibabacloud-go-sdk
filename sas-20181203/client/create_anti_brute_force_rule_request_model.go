// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAntiBruteForceRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultRule(v bool) *CreateAntiBruteForceRuleRequest
	GetDefaultRule() *bool
	SetFailCount(v int32) *CreateAntiBruteForceRuleRequest
	GetFailCount() *int32
	SetForbiddenTime(v int32) *CreateAntiBruteForceRuleRequest
	GetForbiddenTime() *int32
	SetName(v string) *CreateAntiBruteForceRuleRequest
	GetName() *string
	SetProtocolType(v *CreateAntiBruteForceRuleRequestProtocolType) *CreateAntiBruteForceRuleRequest
	GetProtocolType() *CreateAntiBruteForceRuleRequestProtocolType
	SetResourceDirectoryAccountId(v int64) *CreateAntiBruteForceRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *CreateAntiBruteForceRuleRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *CreateAntiBruteForceRuleRequest
	GetSourceIp() *string
	SetSpan(v int32) *CreateAntiBruteForceRuleRequest
	GetSpan() *int32
	SetUuidList(v []*string) *CreateAntiBruteForceRuleRequest
	GetUuidList() []*string
}

type CreateAntiBruteForceRuleRequest struct {
	// Specifies whether the anti-brute-force rule is set as the default rule. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// > If an asset is not covered by other rules, the default rule is applied.
	//
	// example:
	//
	// true
	DefaultRule *bool `json:"DefaultRule,omitempty" xml:"DefaultRule,omitempty"`
	// Specifies the threshold for the number of account logon failures. Unit: times. Valid values: 2, 3, 4, 5, 10, 50, 80, and 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	FailCount *int32 `json:"FailCount,omitempty" xml:"FailCount,omitempty"`
	// Specifies the duration for which an account is prohibited from logging on, in minutes. Valid values:
	//
	// - **5**: 5 minutes
	//
	// - **15**: 15 minutes
	//
	// - **30**: 30 minutes
	//
	// - **60**: 1 hour
	//
	// - **120**: 2 hours
	//
	// - **360**: 6 hours
	//
	// - **720**: 12 hours
	//
	// - **1440**: 24 hours
	//
	// - **10080**: 7 days
	//
	// - **52560000**: Permanent (100 years)
	//
	// This parameter is required.
	//
	// example:
	//
	// 5
	ForbiddenTime *int32 `json:"ForbiddenTime,omitempty" xml:"ForbiddenTime,omitempty"`
	// The name of the anti-brute-force rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestAntiBruteForceRule
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The protocol types supported for interception by the anti-brute-force rule.
	ProtocolType *CreateAntiBruteForceRuleRequestProtocolType `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty" type:"Struct"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 192.168.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// Specifies the time threshold for failed account logons, in minutes. Valid values:
	//
	// - **1**: 1 minute
	//
	// - **2**: 2 minutes
	//
	// - **5**: 5 minutes
	//
	// - **10**: 10 minutes
	//
	// - **15**: 15 minutes
	//
	// > The Span, FailCount, and ForbiddenTime parameters combine to form an anti-brute-force rule. This rule specifies that if the number of failed account logons exceeds the specified threshold within the specified time span, the account is prohibited from logging on for the specified duration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Span *int32 `json:"Span,omitempty" xml:"Span,omitempty"`
	// The array of UUIDs of the servers to which the anti-brute-force rule applies.
	//
	// This parameter is required.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s CreateAntiBruteForceRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAntiBruteForceRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateAntiBruteForceRuleRequest) GetDefaultRule() *bool {
	return s.DefaultRule
}

func (s *CreateAntiBruteForceRuleRequest) GetFailCount() *int32 {
	return s.FailCount
}

func (s *CreateAntiBruteForceRuleRequest) GetForbiddenTime() *int32 {
	return s.ForbiddenTime
}

func (s *CreateAntiBruteForceRuleRequest) GetName() *string {
	return s.Name
}

func (s *CreateAntiBruteForceRuleRequest) GetProtocolType() *CreateAntiBruteForceRuleRequestProtocolType {
	return s.ProtocolType
}

func (s *CreateAntiBruteForceRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateAntiBruteForceRuleRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateAntiBruteForceRuleRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *CreateAntiBruteForceRuleRequest) GetSpan() *int32 {
	return s.Span
}

func (s *CreateAntiBruteForceRuleRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *CreateAntiBruteForceRuleRequest) SetDefaultRule(v bool) *CreateAntiBruteForceRuleRequest {
	s.DefaultRule = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetFailCount(v int32) *CreateAntiBruteForceRuleRequest {
	s.FailCount = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetForbiddenTime(v int32) *CreateAntiBruteForceRuleRequest {
	s.ForbiddenTime = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetName(v string) *CreateAntiBruteForceRuleRequest {
	s.Name = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetProtocolType(v *CreateAntiBruteForceRuleRequestProtocolType) *CreateAntiBruteForceRuleRequest {
	s.ProtocolType = v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetResourceDirectoryAccountId(v int64) *CreateAntiBruteForceRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetResourceOwnerId(v int64) *CreateAntiBruteForceRuleRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetSourceIp(v string) *CreateAntiBruteForceRuleRequest {
	s.SourceIp = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetSpan(v int32) *CreateAntiBruteForceRuleRequest {
	s.Span = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) SetUuidList(v []*string) *CreateAntiBruteForceRuleRequest {
	s.UuidList = v
	return s
}

func (s *CreateAntiBruteForceRuleRequest) Validate() error {
	if s.ProtocolType != nil {
		if err := s.ProtocolType.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAntiBruteForceRuleRequestProtocolType struct {
	// Specifies whether to enable the RDP interception method. Default value: on. Valid values:
	//
	//   - **on**: Enabled.
	//
	//   - **off**: Disabled.
	//
	// example:
	//
	// on
	Rdp *string `json:"Rdp,omitempty" xml:"Rdp,omitempty"`
	// Specifies whether to enable the SQL Server interception method. Default value: off. Valid values:
	//
	//   - **on**: Enabled.
	//
	//   - **off**: Disabled.
	//
	// example:
	//
	// off
	SqlServer *string `json:"SqlServer,omitempty" xml:"SqlServer,omitempty"`
	// Specifies whether to enable the SSH interception method. Default value: on. Valid values:
	//
	//   - **on**: Enabled.
	//
	//   - **off**: Disabled.
	//
	// example:
	//
	// on
	Ssh *string `json:"Ssh,omitempty" xml:"Ssh,omitempty"`
}

func (s CreateAntiBruteForceRuleRequestProtocolType) String() string {
	return dara.Prettify(s)
}

func (s CreateAntiBruteForceRuleRequestProtocolType) GoString() string {
	return s.String()
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) GetRdp() *string {
	return s.Rdp
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) GetSqlServer() *string {
	return s.SqlServer
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) GetSsh() *string {
	return s.Ssh
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) SetRdp(v string) *CreateAntiBruteForceRuleRequestProtocolType {
	s.Rdp = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) SetSqlServer(v string) *CreateAntiBruteForceRuleRequestProtocolType {
	s.SqlServer = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) SetSsh(v string) *CreateAntiBruteForceRuleRequestProtocolType {
	s.Ssh = &v
	return s
}

func (s *CreateAntiBruteForceRuleRequestProtocolType) Validate() error {
	return dara.Validate(s)
}
