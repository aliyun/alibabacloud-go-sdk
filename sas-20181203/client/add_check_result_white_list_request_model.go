// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCheckResultWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckIds(v []*int64) *AddCheckResultWhiteListRequest
	GetCheckIds() []*int64
	SetClientToken(v string) *AddCheckResultWhiteListRequest
	GetClientToken() *string
	SetDryRun(v bool) *AddCheckResultWhiteListRequest
	GetDryRun() *bool
	SetEffectEndTime(v int64) *AddCheckResultWhiteListRequest
	GetEffectEndTime() *int64
	SetEffectStartTime(v int64) *AddCheckResultWhiteListRequest
	GetEffectStartTime() *int64
	SetEffectType(v string) *AddCheckResultWhiteListRequest
	GetEffectType() *string
	SetInstanceIds(v []*string) *AddCheckResultWhiteListRequest
	GetInstanceIds() []*string
	SetRemark(v string) *AddCheckResultWhiteListRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *AddCheckResultWhiteListRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleType(v string) *AddCheckResultWhiteListRequest
	GetRuleType() *string
}

type AddCheckResultWhiteListRequest struct {
	// The IDs of the check items.
	//
	// > Call the [ListCheckResult](~~ListCheckResult~~) operation to obtain this parameter.
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request. Different requests must use different tokens. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. A value of true indicates that only the request is checked and no actual operation is performed. A value of false indicates that the request is normally executed. Default value: false.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The end time when the whitelist takes effect. The value is a UNIX timestamp in milliseconds. This parameter is required when EffectType is set to CUSTOM, and the value must be greater than or equal to the value of EffectStartTime.
	//
	// example:
	//
	// 1774915200000
	EffectEndTime *int64 `json:"EffectEndTime,omitempty" xml:"EffectEndTime,omitempty"`
	// The start time when the whitelist takes effect. The value is a UNIX timestamp in milliseconds. This parameter is required when EffectType is set to CUSTOM.
	//
	// example:
	//
	// 1767225600000
	EffectStartTime *int64 `json:"EffectStartTime,omitempty" xml:"EffectStartTime,omitempty"`
	// The effective mode of the whitelist.
	//
	// example:
	//
	// PERMANENT
	EffectType *string `json:"EffectType,omitempty" xml:"EffectType,omitempty"`
	// The instance IDs of the cloud service instances to be added to the whitelist. Separate multiple instance IDs with commas (,).
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The remark. The maximum size is 65,535 bytes.
	//
	// example:
	//
	// Sample remark for whitelisting
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule type. Default value: **WHITE**. Valid values:
	//
	// - **WHITE**: Adds the check items to the whitelist.
	//
	// example:
	//
	// WHITE
	RuleType *string `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
}

func (s AddCheckResultWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCheckResultWhiteListRequest) GoString() string {
	return s.String()
}

func (s *AddCheckResultWhiteListRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *AddCheckResultWhiteListRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddCheckResultWhiteListRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AddCheckResultWhiteListRequest) GetEffectEndTime() *int64 {
	return s.EffectEndTime
}

func (s *AddCheckResultWhiteListRequest) GetEffectStartTime() *int64 {
	return s.EffectStartTime
}

func (s *AddCheckResultWhiteListRequest) GetEffectType() *string {
	return s.EffectType
}

func (s *AddCheckResultWhiteListRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *AddCheckResultWhiteListRequest) GetRemark() *string {
	return s.Remark
}

func (s *AddCheckResultWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddCheckResultWhiteListRequest) GetRuleType() *string {
	return s.RuleType
}

func (s *AddCheckResultWhiteListRequest) SetCheckIds(v []*int64) *AddCheckResultWhiteListRequest {
	s.CheckIds = v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetClientToken(v string) *AddCheckResultWhiteListRequest {
	s.ClientToken = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetDryRun(v bool) *AddCheckResultWhiteListRequest {
	s.DryRun = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetEffectEndTime(v int64) *AddCheckResultWhiteListRequest {
	s.EffectEndTime = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetEffectStartTime(v int64) *AddCheckResultWhiteListRequest {
	s.EffectStartTime = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetEffectType(v string) *AddCheckResultWhiteListRequest {
	s.EffectType = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetInstanceIds(v []*string) *AddCheckResultWhiteListRequest {
	s.InstanceIds = v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetRemark(v string) *AddCheckResultWhiteListRequest {
	s.Remark = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetResourceDirectoryAccountId(v int64) *AddCheckResultWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) SetRuleType(v string) *AddCheckResultWhiteListRequest {
	s.RuleType = &v
	return s
}

func (s *AddCheckResultWhiteListRequest) Validate() error {
	return dara.Validate(s)
}
