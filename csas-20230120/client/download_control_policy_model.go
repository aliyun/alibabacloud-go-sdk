// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlPolicy interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *DownloadControlPolicy
	GetDescription() *string
	SetDevTags(v []*string) *DownloadControlPolicy
	GetDevTags() []*string
	SetDeviceGroupIds(v []*string) *DownloadControlPolicy
	GetDeviceGroupIds() []*string
	SetDownloadAction(v string) *DownloadControlPolicy
	GetDownloadAction() *string
	SetMatchExpression(v *DownloadControlMatchExpression) *DownloadControlPolicy
	GetMatchExpression() *DownloadControlMatchExpression
	SetMatchMode(v string) *DownloadControlPolicy
	GetMatchMode() *string
	SetPolicyId(v string) *DownloadControlPolicy
	GetPolicyId() *string
	SetPolicyName(v string) *DownloadControlPolicy
	GetPolicyName() *string
	SetPopHintConfig(v *DownloadControlHintConfig) *DownloadControlPolicy
	GetPopHintConfig() *DownloadControlHintConfig
	SetPriority(v int32) *DownloadControlPolicy
	GetPriority() *int32
	SetStatus(v string) *DownloadControlPolicy
	GetStatus() *string
	SetTargetIds(v []*string) *DownloadControlPolicy
	GetTargetIds() []*string
	SetTargetType(v string) *DownloadControlPolicy
	GetTargetType() *string
	SetUserGroupIds(v []*string) *DownloadControlPolicy
	GetUserGroupIds() []*string
}

type DownloadControlPolicy struct {
	Description     *string                         `json:"Description,omitempty" xml:"Description,omitempty"`
	DevTags         []*string                       `json:"DevTags,omitempty" xml:"DevTags,omitempty" type:"Repeated"`
	DeviceGroupIds  []*string                       `json:"DeviceGroupIds,omitempty" xml:"DeviceGroupIds,omitempty" type:"Repeated"`
	DownloadAction  *string                         `json:"DownloadAction,omitempty" xml:"DownloadAction,omitempty"`
	MatchExpression *DownloadControlMatchExpression `json:"MatchExpression,omitempty" xml:"MatchExpression,omitempty"`
	MatchMode       *string                         `json:"MatchMode,omitempty" xml:"MatchMode,omitempty"`
	PolicyId        *string                         `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	PolicyName      *string                         `json:"PolicyName,omitempty" xml:"PolicyName,omitempty"`
	PopHintConfig   *DownloadControlHintConfig      `json:"PopHintConfig,omitempty" xml:"PopHintConfig,omitempty"`
	Priority        *int32                          `json:"Priority,omitempty" xml:"Priority,omitempty"`
	Status          *string                         `json:"Status,omitempty" xml:"Status,omitempty"`
	TargetIds       []*string                       `json:"TargetIds,omitempty" xml:"TargetIds,omitempty" type:"Repeated"`
	TargetType      *string                         `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	UserGroupIds    []*string                       `json:"UserGroupIds,omitempty" xml:"UserGroupIds,omitempty" type:"Repeated"`
}

func (s DownloadControlPolicy) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlPolicy) GoString() string {
	return s.String()
}

func (s *DownloadControlPolicy) GetDescription() *string {
	return s.Description
}

func (s *DownloadControlPolicy) GetDevTags() []*string {
	return s.DevTags
}

func (s *DownloadControlPolicy) GetDeviceGroupIds() []*string {
	return s.DeviceGroupIds
}

func (s *DownloadControlPolicy) GetDownloadAction() *string {
	return s.DownloadAction
}

func (s *DownloadControlPolicy) GetMatchExpression() *DownloadControlMatchExpression {
	return s.MatchExpression
}

func (s *DownloadControlPolicy) GetMatchMode() *string {
	return s.MatchMode
}

func (s *DownloadControlPolicy) GetPolicyId() *string {
	return s.PolicyId
}

func (s *DownloadControlPolicy) GetPolicyName() *string {
	return s.PolicyName
}

func (s *DownloadControlPolicy) GetPopHintConfig() *DownloadControlHintConfig {
	return s.PopHintConfig
}

func (s *DownloadControlPolicy) GetPriority() *int32 {
	return s.Priority
}

func (s *DownloadControlPolicy) GetStatus() *string {
	return s.Status
}

func (s *DownloadControlPolicy) GetTargetIds() []*string {
	return s.TargetIds
}

func (s *DownloadControlPolicy) GetTargetType() *string {
	return s.TargetType
}

func (s *DownloadControlPolicy) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *DownloadControlPolicy) SetDescription(v string) *DownloadControlPolicy {
	s.Description = &v
	return s
}

func (s *DownloadControlPolicy) SetDevTags(v []*string) *DownloadControlPolicy {
	s.DevTags = v
	return s
}

func (s *DownloadControlPolicy) SetDeviceGroupIds(v []*string) *DownloadControlPolicy {
	s.DeviceGroupIds = v
	return s
}

func (s *DownloadControlPolicy) SetDownloadAction(v string) *DownloadControlPolicy {
	s.DownloadAction = &v
	return s
}

func (s *DownloadControlPolicy) SetMatchExpression(v *DownloadControlMatchExpression) *DownloadControlPolicy {
	s.MatchExpression = v
	return s
}

func (s *DownloadControlPolicy) SetMatchMode(v string) *DownloadControlPolicy {
	s.MatchMode = &v
	return s
}

func (s *DownloadControlPolicy) SetPolicyId(v string) *DownloadControlPolicy {
	s.PolicyId = &v
	return s
}

func (s *DownloadControlPolicy) SetPolicyName(v string) *DownloadControlPolicy {
	s.PolicyName = &v
	return s
}

func (s *DownloadControlPolicy) SetPopHintConfig(v *DownloadControlHintConfig) *DownloadControlPolicy {
	s.PopHintConfig = v
	return s
}

func (s *DownloadControlPolicy) SetPriority(v int32) *DownloadControlPolicy {
	s.Priority = &v
	return s
}

func (s *DownloadControlPolicy) SetStatus(v string) *DownloadControlPolicy {
	s.Status = &v
	return s
}

func (s *DownloadControlPolicy) SetTargetIds(v []*string) *DownloadControlPolicy {
	s.TargetIds = v
	return s
}

func (s *DownloadControlPolicy) SetTargetType(v string) *DownloadControlPolicy {
	s.TargetType = &v
	return s
}

func (s *DownloadControlPolicy) SetUserGroupIds(v []*string) *DownloadControlPolicy {
	s.UserGroupIds = v
	return s
}

func (s *DownloadControlPolicy) Validate() error {
	if s.MatchExpression != nil {
		if err := s.MatchExpression.Validate(); err != nil {
			return err
		}
	}
	if s.PopHintConfig != nil {
		if err := s.PopHintConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}
