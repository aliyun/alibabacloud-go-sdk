// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCheckInstanceResultWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckGroupId(v string) *AddCheckInstanceResultWhiteListRequest
	GetCheckGroupId() *string
	SetCheckId(v int64) *AddCheckInstanceResultWhiteListRequest
	GetCheckId() *int64
	SetClientToken(v string) *AddCheckInstanceResultWhiteListRequest
	GetClientToken() *string
	SetDryRun(v bool) *AddCheckInstanceResultWhiteListRequest
	GetDryRun() *bool
	SetEffectEndTime(v int64) *AddCheckInstanceResultWhiteListRequest
	GetEffectEndTime() *int64
	SetEffectStartTime(v int64) *AddCheckInstanceResultWhiteListRequest
	GetEffectStartTime() *int64
	SetEffectType(v string) *AddCheckInstanceResultWhiteListRequest
	GetEffectType() *string
	SetInstanceIds(v []*string) *AddCheckInstanceResultWhiteListRequest
	GetInstanceIds() []*string
	SetInstanceList(v []*AddCheckInstanceResultWhiteListRequestInstanceList) *AddCheckInstanceResultWhiteListRequest
	GetInstanceList() []*AddCheckInstanceResultWhiteListRequestInstanceList
	SetRemark(v string) *AddCheckInstanceResultWhiteListRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *AddCheckInstanceResultWhiteListRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleType(v string) *AddCheckInstanceResultWhiteListRequest
	GetRuleType() *string
}

type AddCheckInstanceResultWhiteListRequest struct {
	// The ID of the check group to which the check item belongs.
	//
	// example:
	//
	// cQFq20UzZ49K6gRSJD1301****
	CheckGroupId *string `json:"CheckGroupId,omitempty" xml:"CheckGroupId,omitempty"`
	// The ID of the check item.
	//
	// > Call the [ListCheckResult](~~ListCheckResult~~) operation to obtain this parameter.
	//
	// example:
	//
	// 132
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You must use different tokens for different requests. The token can only contain ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. A value of true indicates that only the request is prechecked and the actual operation is not performed. A value of false indicates that the request is normally executed. Default value: false.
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
	// The instance IDs of the assets.
	InstanceIds []*string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty" type:"Repeated"`
	// The information about the asset instances.
	InstanceList []*AddCheckInstanceResultWhiteListRequestInstanceList `json:"InstanceList,omitempty" xml:"InstanceList,omitempty" type:"Repeated"`
	// The remark. The maximum length is 65,535 bytes.
	//
	// example:
	//
	// Sample whitelist remark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the rule. Default value: **WHITE**. Valid values:
	//
	// - WHITE: Adds the instance to the whitelist.
	//
	// example:
	//
	// WHITE
	RuleType *string `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
}

func (s AddCheckInstanceResultWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCheckInstanceResultWhiteListRequest) GoString() string {
	return s.String()
}

func (s *AddCheckInstanceResultWhiteListRequest) GetCheckGroupId() *string {
	return s.CheckGroupId
}

func (s *AddCheckInstanceResultWhiteListRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *AddCheckInstanceResultWhiteListRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddCheckInstanceResultWhiteListRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AddCheckInstanceResultWhiteListRequest) GetEffectEndTime() *int64 {
	return s.EffectEndTime
}

func (s *AddCheckInstanceResultWhiteListRequest) GetEffectStartTime() *int64 {
	return s.EffectStartTime
}

func (s *AddCheckInstanceResultWhiteListRequest) GetEffectType() *string {
	return s.EffectType
}

func (s *AddCheckInstanceResultWhiteListRequest) GetInstanceIds() []*string {
	return s.InstanceIds
}

func (s *AddCheckInstanceResultWhiteListRequest) GetInstanceList() []*AddCheckInstanceResultWhiteListRequestInstanceList {
	return s.InstanceList
}

func (s *AddCheckInstanceResultWhiteListRequest) GetRemark() *string {
	return s.Remark
}

func (s *AddCheckInstanceResultWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddCheckInstanceResultWhiteListRequest) GetRuleType() *string {
	return s.RuleType
}

func (s *AddCheckInstanceResultWhiteListRequest) SetCheckGroupId(v string) *AddCheckInstanceResultWhiteListRequest {
	s.CheckGroupId = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetCheckId(v int64) *AddCheckInstanceResultWhiteListRequest {
	s.CheckId = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetClientToken(v string) *AddCheckInstanceResultWhiteListRequest {
	s.ClientToken = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetDryRun(v bool) *AddCheckInstanceResultWhiteListRequest {
	s.DryRun = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetEffectEndTime(v int64) *AddCheckInstanceResultWhiteListRequest {
	s.EffectEndTime = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetEffectStartTime(v int64) *AddCheckInstanceResultWhiteListRequest {
	s.EffectStartTime = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetEffectType(v string) *AddCheckInstanceResultWhiteListRequest {
	s.EffectType = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetInstanceIds(v []*string) *AddCheckInstanceResultWhiteListRequest {
	s.InstanceIds = v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetInstanceList(v []*AddCheckInstanceResultWhiteListRequestInstanceList) *AddCheckInstanceResultWhiteListRequest {
	s.InstanceList = v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetRemark(v string) *AddCheckInstanceResultWhiteListRequest {
	s.Remark = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetResourceDirectoryAccountId(v int64) *AddCheckInstanceResultWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) SetRuleType(v string) *AddCheckInstanceResultWhiteListRequest {
	s.RuleType = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequest) Validate() error {
	if s.InstanceList != nil {
		for _, item := range s.InstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddCheckInstanceResultWhiteListRequestInstanceList struct {
	// The instance ID of the asset.
	//
	// > Invoke the [ListCheckInstanceResult](~~ListCheckInstanceResult~~) operation to obtain this parameter.
	//
	// example:
	//
	// i-wz9fdluqx20mp2x7****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region where the asset resides.
	//
	// > Call the [ListCheckInstanceResult](~~ListCheckInstanceResult~~) operation to obtain this parameter.
	//
	// example:
	//
	// cn-hongkong
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s AddCheckInstanceResultWhiteListRequestInstanceList) String() string {
	return dara.Prettify(s)
}

func (s AddCheckInstanceResultWhiteListRequestInstanceList) GoString() string {
	return s.String()
}

func (s *AddCheckInstanceResultWhiteListRequestInstanceList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AddCheckInstanceResultWhiteListRequestInstanceList) GetRegionId() *string {
	return s.RegionId
}

func (s *AddCheckInstanceResultWhiteListRequestInstanceList) SetInstanceId(v string) *AddCheckInstanceResultWhiteListRequestInstanceList {
	s.InstanceId = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequestInstanceList) SetRegionId(v string) *AddCheckInstanceResultWhiteListRequestInstanceList {
	s.RegionId = &v
	return s
}

func (s *AddCheckInstanceResultWhiteListRequestInstanceList) Validate() error {
	return dara.Validate(s)
}
