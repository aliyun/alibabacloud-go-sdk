// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCheckConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddedCheck(v []*CreateCheckConfigShrinkRequestAddedCheck) *CreateCheckConfigShrinkRequest
	GetAddedCheck() []*CreateCheckConfigShrinkRequestAddedCheck
	SetConfigRequirementIdsShrink(v string) *CreateCheckConfigShrinkRequest
	GetConfigRequirementIdsShrink() *string
	SetConfigStandardIdsShrink(v string) *CreateCheckConfigShrinkRequest
	GetConfigStandardIdsShrink() *string
	SetCycleDays(v []*int32) *CreateCheckConfigShrinkRequest
	GetCycleDays() []*int32
	SetDaysOfMonth(v []*int32) *CreateCheckConfigShrinkRequest
	GetDaysOfMonth() []*int32
	SetEnableAddCheck(v bool) *CreateCheckConfigShrinkRequest
	GetEnableAddCheck() *bool
	SetEnableAutoCheck(v bool) *CreateCheckConfigShrinkRequest
	GetEnableAutoCheck() *bool
	SetEndTime(v int32) *CreateCheckConfigShrinkRequest
	GetEndTime() *int32
	SetEndTimeSeconds(v int32) *CreateCheckConfigShrinkRequest
	GetEndTimeSeconds() *int32
	SetFrequency(v string) *CreateCheckConfigShrinkRequest
	GetFrequency() *string
	SetRemovedCheck(v []*CreateCheckConfigShrinkRequestRemovedCheck) *CreateCheckConfigShrinkRequest
	GetRemovedCheck() []*CreateCheckConfigShrinkRequestRemovedCheck
	SetResourceDirectoryAccountId(v int64) *CreateCheckConfigShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int32) *CreateCheckConfigShrinkRequest
	GetStartTime() *int32
	SetStartTimeSeconds(v int32) *CreateCheckConfigShrinkRequest
	GetStartTimeSeconds() *int32
	SetStrategyName(v string) *CreateCheckConfigShrinkRequest
	GetStrategyName() *string
	SetSystemConfig(v bool) *CreateCheckConfigShrinkRequest
	GetSystemConfig() *bool
	SetType(v string) *CreateCheckConfigShrinkRequest
	GetType() *string
	SetVendors(v []*string) *CreateCheckConfigShrinkRequest
	GetVendors() []*string
}

type CreateCheckConfigShrinkRequest struct {
	// The list of check items added to the policy.
	//
	// example:
	//
	// [{"CheckId":"3","SectionId":513}]
	AddedCheck []*CreateCheckConfigShrinkRequestAddedCheck `json:"AddedCheck,omitempty" xml:"AddedCheck,omitempty" type:"Repeated"`
	// Configures the check policy by using the specified regulation IDs.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the regulation IDs. If the ConfigStandardIds parameter is configured, this parameter does not take effect.
	ConfigRequirementIdsShrink *string `json:"ConfigRequirementIds,omitempty" xml:"ConfigRequirementIds,omitempty"`
	// Configures the check policy by using the specified standard IDs.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the standard IDs.
	//
	// example:
	//
	// {"AddIds":[17,20,5,2,9]}
	ConfigStandardIdsShrink *string `json:"ConfigStandardIds,omitempty" xml:"ConfigStandardIds,omitempty"`
	// The execution time in a cycle. The value indicates the day of the week.
	//
	// example:
	//
	// [1, 2, 3, 4, 5]
	CycleDays []*int32 `json:"CycleDays,omitempty" xml:"CycleDays,omitempty" type:"Repeated"`
	// The specific days of the month for reminders. Valid values: 1 to 31.
	//
	// example:
	//
	// [1,2]
	DaysOfMonth []*int32 `json:"DaysOfMonth,omitempty" xml:"DaysOfMonth,omitempty" type:"Repeated"`
	// Specifies whether to check new check items by default when new check items are added to the selected regulations. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// false
	EnableAddCheck *bool `json:"EnableAddCheck,omitempty" xml:"EnableAddCheck,omitempty"`
	// Specifies whether to enable automatic periodic detection. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	EnableAutoCheck *bool `json:"EnableAutoCheck,omitempty" xml:"EnableAutoCheck,omitempty"`
	// The timestamp of the end time. Unit: milliseconds.
	//
	// > The interval between the start timestamp and the end timestamp cannot exceed **7*	- days.
	//
	// example:
	//
	// 12
	EndTime *int32 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The end time of the policy execution.
	//
	// example:
	//
	// 32399
	EndTimeSeconds *int32 `json:"EndTimeSeconds,omitempty" xml:"EndTimeSeconds,omitempty"`
	// The frequency type. Valid values:
	//
	// - DAILY: Daily.
	//
	// - WEEKLY: Weekly.
	//
	// - MONTHLY: Monthly.
	//
	// - 6HOURLY: Every 6 hours.
	//
	// example:
	//
	// DAILY
	Frequency *string `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The list of check items removed from the policy.
	//
	// example:
	//
	// [{"CheckId":"3","SectionId":513}]
	RemovedCheck []*CreateCheckConfigShrinkRequestRemovedCheck `json:"RemovedCheck,omitempty" xml:"RemovedCheck,omitempty" type:"Repeated"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104xxx
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The timestamp of the start time. Unit: milliseconds.
	//
	// > The interval between the start timestamp and the end timestamp cannot exceed **7*	- days.
	//
	// example:
	//
	// 6
	StartTime *int32 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The start time of the policy execution.
	//
	// example:
	//
	// 25200
	StartTimeSeconds *int32 `json:"StartTimeSeconds,omitempty" xml:"StartTimeSeconds,omitempty"`
	// The policy name.
	//
	// example:
	//
	// Custom baseline policy
	StrategyName *string `json:"StrategyName,omitempty" xml:"StrategyName,omitempty"`
	// Specifies whether to use the automatically generated system configuration. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	SystemConfig *bool `json:"SystemConfig,omitempty" xml:"SystemConfig,omitempty"`
	// This parameter is not required.
	//
	// example:
	//
	// user
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The list of cloud service providers.
	//
	// example:
	//
	// ["ALIYUN"]
	Vendors []*string `json:"Vendors,omitempty" xml:"Vendors,omitempty" type:"Repeated"`
}

func (s CreateCheckConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigShrinkRequest) GetAddedCheck() []*CreateCheckConfigShrinkRequestAddedCheck {
	return s.AddedCheck
}

func (s *CreateCheckConfigShrinkRequest) GetConfigRequirementIdsShrink() *string {
	return s.ConfigRequirementIdsShrink
}

func (s *CreateCheckConfigShrinkRequest) GetConfigStandardIdsShrink() *string {
	return s.ConfigStandardIdsShrink
}

func (s *CreateCheckConfigShrinkRequest) GetCycleDays() []*int32 {
	return s.CycleDays
}

func (s *CreateCheckConfigShrinkRequest) GetDaysOfMonth() []*int32 {
	return s.DaysOfMonth
}

func (s *CreateCheckConfigShrinkRequest) GetEnableAddCheck() *bool {
	return s.EnableAddCheck
}

func (s *CreateCheckConfigShrinkRequest) GetEnableAutoCheck() *bool {
	return s.EnableAutoCheck
}

func (s *CreateCheckConfigShrinkRequest) GetEndTime() *int32 {
	return s.EndTime
}

func (s *CreateCheckConfigShrinkRequest) GetEndTimeSeconds() *int32 {
	return s.EndTimeSeconds
}

func (s *CreateCheckConfigShrinkRequest) GetFrequency() *string {
	return s.Frequency
}

func (s *CreateCheckConfigShrinkRequest) GetRemovedCheck() []*CreateCheckConfigShrinkRequestRemovedCheck {
	return s.RemovedCheck
}

func (s *CreateCheckConfigShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateCheckConfigShrinkRequest) GetStartTime() *int32 {
	return s.StartTime
}

func (s *CreateCheckConfigShrinkRequest) GetStartTimeSeconds() *int32 {
	return s.StartTimeSeconds
}

func (s *CreateCheckConfigShrinkRequest) GetStrategyName() *string {
	return s.StrategyName
}

func (s *CreateCheckConfigShrinkRequest) GetSystemConfig() *bool {
	return s.SystemConfig
}

func (s *CreateCheckConfigShrinkRequest) GetType() *string {
	return s.Type
}

func (s *CreateCheckConfigShrinkRequest) GetVendors() []*string {
	return s.Vendors
}

func (s *CreateCheckConfigShrinkRequest) SetAddedCheck(v []*CreateCheckConfigShrinkRequestAddedCheck) *CreateCheckConfigShrinkRequest {
	s.AddedCheck = v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetConfigRequirementIdsShrink(v string) *CreateCheckConfigShrinkRequest {
	s.ConfigRequirementIdsShrink = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetConfigStandardIdsShrink(v string) *CreateCheckConfigShrinkRequest {
	s.ConfigStandardIdsShrink = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetCycleDays(v []*int32) *CreateCheckConfigShrinkRequest {
	s.CycleDays = v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetDaysOfMonth(v []*int32) *CreateCheckConfigShrinkRequest {
	s.DaysOfMonth = v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetEnableAddCheck(v bool) *CreateCheckConfigShrinkRequest {
	s.EnableAddCheck = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetEnableAutoCheck(v bool) *CreateCheckConfigShrinkRequest {
	s.EnableAutoCheck = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetEndTime(v int32) *CreateCheckConfigShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetEndTimeSeconds(v int32) *CreateCheckConfigShrinkRequest {
	s.EndTimeSeconds = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetFrequency(v string) *CreateCheckConfigShrinkRequest {
	s.Frequency = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetRemovedCheck(v []*CreateCheckConfigShrinkRequestRemovedCheck) *CreateCheckConfigShrinkRequest {
	s.RemovedCheck = v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetResourceDirectoryAccountId(v int64) *CreateCheckConfigShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetStartTime(v int32) *CreateCheckConfigShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetStartTimeSeconds(v int32) *CreateCheckConfigShrinkRequest {
	s.StartTimeSeconds = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetStrategyName(v string) *CreateCheckConfigShrinkRequest {
	s.StrategyName = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetSystemConfig(v bool) *CreateCheckConfigShrinkRequest {
	s.SystemConfig = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetType(v string) *CreateCheckConfigShrinkRequest {
	s.Type = &v
	return s
}

func (s *CreateCheckConfigShrinkRequest) SetVendors(v []*string) *CreateCheckConfigShrinkRequest {
	s.Vendors = v
	return s
}

func (s *CreateCheckConfigShrinkRequest) Validate() error {
	if s.AddedCheck != nil {
		for _, item := range s.AddedCheck {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RemovedCheck != nil {
		for _, item := range s.RemovedCheck {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCheckConfigShrinkRequestAddedCheck struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the check item ID.
	//
	// example:
	//
	// 3
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The section ID of the check item.
	//
	// example:
	//
	// 513
	SectionId *int64 `json:"SectionId,omitempty" xml:"SectionId,omitempty"`
}

func (s CreateCheckConfigShrinkRequestAddedCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigShrinkRequestAddedCheck) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigShrinkRequestAddedCheck) GetCheckId() *int64 {
	return s.CheckId
}

func (s *CreateCheckConfigShrinkRequestAddedCheck) GetSectionId() *int64 {
	return s.SectionId
}

func (s *CreateCheckConfigShrinkRequestAddedCheck) SetCheckId(v int64) *CreateCheckConfigShrinkRequestAddedCheck {
	s.CheckId = &v
	return s
}

func (s *CreateCheckConfigShrinkRequestAddedCheck) SetSectionId(v int64) *CreateCheckConfigShrinkRequestAddedCheck {
	s.SectionId = &v
	return s
}

func (s *CreateCheckConfigShrinkRequestAddedCheck) Validate() error {
	return dara.Validate(s)
}

type CreateCheckConfigShrinkRequestRemovedCheck struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the check item ID.
	//
	// example:
	//
	// 3
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The section ID of the check item.
	//
	// example:
	//
	// 513
	SectionId *int64 `json:"SectionId,omitempty" xml:"SectionId,omitempty"`
}

func (s CreateCheckConfigShrinkRequestRemovedCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigShrinkRequestRemovedCheck) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigShrinkRequestRemovedCheck) GetCheckId() *int64 {
	return s.CheckId
}

func (s *CreateCheckConfigShrinkRequestRemovedCheck) GetSectionId() *int64 {
	return s.SectionId
}

func (s *CreateCheckConfigShrinkRequestRemovedCheck) SetCheckId(v int64) *CreateCheckConfigShrinkRequestRemovedCheck {
	s.CheckId = &v
	return s
}

func (s *CreateCheckConfigShrinkRequestRemovedCheck) SetSectionId(v int64) *CreateCheckConfigShrinkRequestRemovedCheck {
	s.SectionId = &v
	return s
}

func (s *CreateCheckConfigShrinkRequestRemovedCheck) Validate() error {
	return dara.Validate(s)
}
