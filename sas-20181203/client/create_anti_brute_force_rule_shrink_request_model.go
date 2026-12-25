// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAntiBruteForceRuleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultRule(v bool) *CreateAntiBruteForceRuleShrinkRequest
	GetDefaultRule() *bool
	SetFailCount(v int32) *CreateAntiBruteForceRuleShrinkRequest
	GetFailCount() *int32
	SetForbiddenTime(v int32) *CreateAntiBruteForceRuleShrinkRequest
	GetForbiddenTime() *int32
	SetName(v string) *CreateAntiBruteForceRuleShrinkRequest
	GetName() *string
	SetProtocolTypeShrink(v string) *CreateAntiBruteForceRuleShrinkRequest
	GetProtocolTypeShrink() *string
	SetResourceDirectoryAccountId(v int64) *CreateAntiBruteForceRuleShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *CreateAntiBruteForceRuleShrinkRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *CreateAntiBruteForceRuleShrinkRequest
	GetSourceIp() *string
	SetSpan(v int32) *CreateAntiBruteForceRuleShrinkRequest
	GetSpan() *int32
	SetUuidList(v []*string) *CreateAntiBruteForceRuleShrinkRequest
	GetUuidList() []*string
}

type CreateAntiBruteForceRuleShrinkRequest struct {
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
	ProtocolTypeShrink *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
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

func (s CreateAntiBruteForceRuleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAntiBruteForceRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetDefaultRule() *bool {
	return s.DefaultRule
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetFailCount() *int32 {
	return s.FailCount
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetForbiddenTime() *int32 {
	return s.ForbiddenTime
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetProtocolTypeShrink() *string {
	return s.ProtocolTypeShrink
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetSpan() *int32 {
	return s.Span
}

func (s *CreateAntiBruteForceRuleShrinkRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetDefaultRule(v bool) *CreateAntiBruteForceRuleShrinkRequest {
	s.DefaultRule = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetFailCount(v int32) *CreateAntiBruteForceRuleShrinkRequest {
	s.FailCount = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetForbiddenTime(v int32) *CreateAntiBruteForceRuleShrinkRequest {
	s.ForbiddenTime = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetName(v string) *CreateAntiBruteForceRuleShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetProtocolTypeShrink(v string) *CreateAntiBruteForceRuleShrinkRequest {
	s.ProtocolTypeShrink = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetResourceDirectoryAccountId(v int64) *CreateAntiBruteForceRuleShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetResourceOwnerId(v int64) *CreateAntiBruteForceRuleShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetSourceIp(v string) *CreateAntiBruteForceRuleShrinkRequest {
	s.SourceIp = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetSpan(v int32) *CreateAntiBruteForceRuleShrinkRequest {
	s.Span = &v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) SetUuidList(v []*string) *CreateAntiBruteForceRuleShrinkRequest {
	s.UuidList = v
	return s
}

func (s *CreateAntiBruteForceRuleShrinkRequest) Validate() error {
	return dara.Validate(s)
}
