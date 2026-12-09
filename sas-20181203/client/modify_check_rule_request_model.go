// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCheckRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddInstanceList(v []*ModifyCheckRuleRequestAddInstanceList) *ModifyCheckRuleRequest
	GetAddInstanceList() []*ModifyCheckRuleRequestAddInstanceList
	SetDeleteInstanceList(v []*ModifyCheckRuleRequestDeleteInstanceList) *ModifyCheckRuleRequest
	GetDeleteInstanceList() []*ModifyCheckRuleRequestDeleteInstanceList
	SetEffectEndTime(v int64) *ModifyCheckRuleRequest
	GetEffectEndTime() *int64
	SetEffectStartTime(v int64) *ModifyCheckRuleRequest
	GetEffectStartTime() *int64
	SetEffectType(v string) *ModifyCheckRuleRequest
	GetEffectType() *string
	SetRemark(v string) *ModifyCheckRuleRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ModifyCheckRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *ModifyCheckRuleRequest
	GetRuleId() *int64
	SetRuleType(v string) *ModifyCheckRuleRequest
	GetRuleType() *string
	SetScopeType(v string) *ModifyCheckRuleRequest
	GetScopeType() *string
}

type ModifyCheckRuleRequest struct {
	// The list of instances to be added in this rule update. If no instances need to be added, you do not need to specify this parameter.
	AddInstanceList []*ModifyCheckRuleRequestAddInstanceList `json:"AddInstanceList,omitempty" xml:"AddInstanceList,omitempty" type:"Repeated"`
	// The list of instances to be removed in this rule update. If no instances need to be removed, you do not need to specify this parameter.
	DeleteInstanceList []*ModifyCheckRuleRequestDeleteInstanceList `json:"DeleteInstanceList,omitempty" xml:"DeleteInstanceList,omitempty" type:"Repeated"`
	// The end time when the whitelist takes effect. The value is a UNIX timestamp in milliseconds. This parameter is required when EffectType is set to CUSTOM.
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
	// The whitelist effective mode.
	//
	// example:
	//
	// CUSTOM
	EffectType *string `json:"EffectType,omitempty" xml:"EffectType,omitempty"`
	// The remark.
	//
	// example:
	//
	// testRemark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule ID.
	//
	// > You can call the [ListCheckRule](https://help.aliyun.com/document_detail/2590599.html) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9000**
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The rule type. Default value: **WHITE**. Valid values:
	//
	// - **WHITE**: Adds to the whitelist.
	//
	// example:
	//
	// WHITE
	RuleType *string `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
	// The effective scope of the modified rule:
	//
	// - **INSTNACE**: instance.
	//
	// - **ITEM**: check item.
	//
	// example:
	//
	// INSTANCE
	ScopeType *string `json:"ScopeType,omitempty" xml:"ScopeType,omitempty"`
}

func (s ModifyCheckRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCheckRuleRequest) GoString() string {
	return s.String()
}

func (s *ModifyCheckRuleRequest) GetAddInstanceList() []*ModifyCheckRuleRequestAddInstanceList {
	return s.AddInstanceList
}

func (s *ModifyCheckRuleRequest) GetDeleteInstanceList() []*ModifyCheckRuleRequestDeleteInstanceList {
	return s.DeleteInstanceList
}

func (s *ModifyCheckRuleRequest) GetEffectEndTime() *int64 {
	return s.EffectEndTime
}

func (s *ModifyCheckRuleRequest) GetEffectStartTime() *int64 {
	return s.EffectStartTime
}

func (s *ModifyCheckRuleRequest) GetEffectType() *string {
	return s.EffectType
}

func (s *ModifyCheckRuleRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifyCheckRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyCheckRuleRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *ModifyCheckRuleRequest) GetRuleType() *string {
	return s.RuleType
}

func (s *ModifyCheckRuleRequest) GetScopeType() *string {
	return s.ScopeType
}

func (s *ModifyCheckRuleRequest) SetAddInstanceList(v []*ModifyCheckRuleRequestAddInstanceList) *ModifyCheckRuleRequest {
	s.AddInstanceList = v
	return s
}

func (s *ModifyCheckRuleRequest) SetDeleteInstanceList(v []*ModifyCheckRuleRequestDeleteInstanceList) *ModifyCheckRuleRequest {
	s.DeleteInstanceList = v
	return s
}

func (s *ModifyCheckRuleRequest) SetEffectEndTime(v int64) *ModifyCheckRuleRequest {
	s.EffectEndTime = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetEffectStartTime(v int64) *ModifyCheckRuleRequest {
	s.EffectStartTime = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetEffectType(v string) *ModifyCheckRuleRequest {
	s.EffectType = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetRemark(v string) *ModifyCheckRuleRequest {
	s.Remark = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetResourceDirectoryAccountId(v int64) *ModifyCheckRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetRuleId(v int64) *ModifyCheckRuleRequest {
	s.RuleId = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetRuleType(v string) *ModifyCheckRuleRequest {
	s.RuleType = &v
	return s
}

func (s *ModifyCheckRuleRequest) SetScopeType(v string) *ModifyCheckRuleRequest {
	s.ScopeType = &v
	return s
}

func (s *ModifyCheckRuleRequest) Validate() error {
	if s.AddInstanceList != nil {
		for _, item := range s.AddInstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DeleteInstanceList != nil {
		for _, item := range s.DeleteInstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyCheckRuleRequestAddInstanceList struct {
	// The instance ID of the asset.
	//
	// example:
	//
	// i-wz9g8ljygfqs1ez3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the asset.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyCheckRuleRequestAddInstanceList) String() string {
	return dara.Prettify(s)
}

func (s ModifyCheckRuleRequestAddInstanceList) GoString() string {
	return s.String()
}

func (s *ModifyCheckRuleRequestAddInstanceList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyCheckRuleRequestAddInstanceList) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyCheckRuleRequestAddInstanceList) SetInstanceId(v string) *ModifyCheckRuleRequestAddInstanceList {
	s.InstanceId = &v
	return s
}

func (s *ModifyCheckRuleRequestAddInstanceList) SetRegionId(v string) *ModifyCheckRuleRequestAddInstanceList {
	s.RegionId = &v
	return s
}

func (s *ModifyCheckRuleRequestAddInstanceList) Validate() error {
	return dara.Validate(s)
}

type ModifyCheckRuleRequestDeleteInstanceList struct {
	// The instance ID of the asset.
	//
	// example:
	//
	// i-8vb0e8qdaj0yyxjo****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the asset.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyCheckRuleRequestDeleteInstanceList) String() string {
	return dara.Prettify(s)
}

func (s ModifyCheckRuleRequestDeleteInstanceList) GoString() string {
	return s.String()
}

func (s *ModifyCheckRuleRequestDeleteInstanceList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyCheckRuleRequestDeleteInstanceList) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyCheckRuleRequestDeleteInstanceList) SetInstanceId(v string) *ModifyCheckRuleRequestDeleteInstanceList {
	s.InstanceId = &v
	return s
}

func (s *ModifyCheckRuleRequestDeleteInstanceList) SetRegionId(v string) *ModifyCheckRuleRequestDeleteInstanceList {
	s.RegionId = &v
	return s
}

func (s *ModifyCheckRuleRequestDeleteInstanceList) Validate() error {
	return dara.Validate(s)
}
