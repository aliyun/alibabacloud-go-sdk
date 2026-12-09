// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCheckConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddedCheck(v []*CreateCheckConfigRequestAddedCheck) *CreateCheckConfigRequest
	GetAddedCheck() []*CreateCheckConfigRequestAddedCheck
	SetConfigRequirementIds(v *CreateCheckConfigRequestConfigRequirementIds) *CreateCheckConfigRequest
	GetConfigRequirementIds() *CreateCheckConfigRequestConfigRequirementIds
	SetConfigStandardIds(v *CreateCheckConfigRequestConfigStandardIds) *CreateCheckConfigRequest
	GetConfigStandardIds() *CreateCheckConfigRequestConfigStandardIds
	SetCycleDays(v []*int32) *CreateCheckConfigRequest
	GetCycleDays() []*int32
	SetDaysOfMonth(v []*int32) *CreateCheckConfigRequest
	GetDaysOfMonth() []*int32
	SetEnableAddCheck(v bool) *CreateCheckConfigRequest
	GetEnableAddCheck() *bool
	SetEnableAutoCheck(v bool) *CreateCheckConfigRequest
	GetEnableAutoCheck() *bool
	SetEndTime(v int32) *CreateCheckConfigRequest
	GetEndTime() *int32
	SetEndTimeSeconds(v int32) *CreateCheckConfigRequest
	GetEndTimeSeconds() *int32
	SetFrequency(v string) *CreateCheckConfigRequest
	GetFrequency() *string
	SetRemovedCheck(v []*CreateCheckConfigRequestRemovedCheck) *CreateCheckConfigRequest
	GetRemovedCheck() []*CreateCheckConfigRequestRemovedCheck
	SetResourceDirectoryAccountId(v int64) *CreateCheckConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int32) *CreateCheckConfigRequest
	GetStartTime() *int32
	SetStartTimeSeconds(v int32) *CreateCheckConfigRequest
	GetStartTimeSeconds() *int32
	SetStrategyName(v string) *CreateCheckConfigRequest
	GetStrategyName() *string
	SetSystemConfig(v bool) *CreateCheckConfigRequest
	GetSystemConfig() *bool
	SetType(v string) *CreateCheckConfigRequest
	GetType() *string
	SetVendors(v []*string) *CreateCheckConfigRequest
	GetVendors() []*string
}

type CreateCheckConfigRequest struct {
	// The list of check items added to the policy.
	//
	// example:
	//
	// [{"CheckId":"3","SectionId":513}]
	AddedCheck []*CreateCheckConfigRequestAddedCheck `json:"AddedCheck,omitempty" xml:"AddedCheck,omitempty" type:"Repeated"`
	// Configures the check policy by using the specified regulation IDs.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the regulation IDs. If the ConfigStandardIds parameter is configured, this parameter does not take effect.
	ConfigRequirementIds *CreateCheckConfigRequestConfigRequirementIds `json:"ConfigRequirementIds,omitempty" xml:"ConfigRequirementIds,omitempty" type:"Struct"`
	// Configures the check policy by using the specified standard IDs.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the standard IDs.
	//
	// example:
	//
	// {"AddIds":[17,20,5,2,9]}
	ConfigStandardIds *CreateCheckConfigRequestConfigStandardIds `json:"ConfigStandardIds,omitempty" xml:"ConfigStandardIds,omitempty" type:"Struct"`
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
	RemovedCheck []*CreateCheckConfigRequestRemovedCheck `json:"RemovedCheck,omitempty" xml:"RemovedCheck,omitempty" type:"Repeated"`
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

func (s CreateCheckConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigRequest) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigRequest) GetAddedCheck() []*CreateCheckConfigRequestAddedCheck {
	return s.AddedCheck
}

func (s *CreateCheckConfigRequest) GetConfigRequirementIds() *CreateCheckConfigRequestConfigRequirementIds {
	return s.ConfigRequirementIds
}

func (s *CreateCheckConfigRequest) GetConfigStandardIds() *CreateCheckConfigRequestConfigStandardIds {
	return s.ConfigStandardIds
}

func (s *CreateCheckConfigRequest) GetCycleDays() []*int32 {
	return s.CycleDays
}

func (s *CreateCheckConfigRequest) GetDaysOfMonth() []*int32 {
	return s.DaysOfMonth
}

func (s *CreateCheckConfigRequest) GetEnableAddCheck() *bool {
	return s.EnableAddCheck
}

func (s *CreateCheckConfigRequest) GetEnableAutoCheck() *bool {
	return s.EnableAutoCheck
}

func (s *CreateCheckConfigRequest) GetEndTime() *int32 {
	return s.EndTime
}

func (s *CreateCheckConfigRequest) GetEndTimeSeconds() *int32 {
	return s.EndTimeSeconds
}

func (s *CreateCheckConfigRequest) GetFrequency() *string {
	return s.Frequency
}

func (s *CreateCheckConfigRequest) GetRemovedCheck() []*CreateCheckConfigRequestRemovedCheck {
	return s.RemovedCheck
}

func (s *CreateCheckConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateCheckConfigRequest) GetStartTime() *int32 {
	return s.StartTime
}

func (s *CreateCheckConfigRequest) GetStartTimeSeconds() *int32 {
	return s.StartTimeSeconds
}

func (s *CreateCheckConfigRequest) GetStrategyName() *string {
	return s.StrategyName
}

func (s *CreateCheckConfigRequest) GetSystemConfig() *bool {
	return s.SystemConfig
}

func (s *CreateCheckConfigRequest) GetType() *string {
	return s.Type
}

func (s *CreateCheckConfigRequest) GetVendors() []*string {
	return s.Vendors
}

func (s *CreateCheckConfigRequest) SetAddedCheck(v []*CreateCheckConfigRequestAddedCheck) *CreateCheckConfigRequest {
	s.AddedCheck = v
	return s
}

func (s *CreateCheckConfigRequest) SetConfigRequirementIds(v *CreateCheckConfigRequestConfigRequirementIds) *CreateCheckConfigRequest {
	s.ConfigRequirementIds = v
	return s
}

func (s *CreateCheckConfigRequest) SetConfigStandardIds(v *CreateCheckConfigRequestConfigStandardIds) *CreateCheckConfigRequest {
	s.ConfigStandardIds = v
	return s
}

func (s *CreateCheckConfigRequest) SetCycleDays(v []*int32) *CreateCheckConfigRequest {
	s.CycleDays = v
	return s
}

func (s *CreateCheckConfigRequest) SetDaysOfMonth(v []*int32) *CreateCheckConfigRequest {
	s.DaysOfMonth = v
	return s
}

func (s *CreateCheckConfigRequest) SetEnableAddCheck(v bool) *CreateCheckConfigRequest {
	s.EnableAddCheck = &v
	return s
}

func (s *CreateCheckConfigRequest) SetEnableAutoCheck(v bool) *CreateCheckConfigRequest {
	s.EnableAutoCheck = &v
	return s
}

func (s *CreateCheckConfigRequest) SetEndTime(v int32) *CreateCheckConfigRequest {
	s.EndTime = &v
	return s
}

func (s *CreateCheckConfigRequest) SetEndTimeSeconds(v int32) *CreateCheckConfigRequest {
	s.EndTimeSeconds = &v
	return s
}

func (s *CreateCheckConfigRequest) SetFrequency(v string) *CreateCheckConfigRequest {
	s.Frequency = &v
	return s
}

func (s *CreateCheckConfigRequest) SetRemovedCheck(v []*CreateCheckConfigRequestRemovedCheck) *CreateCheckConfigRequest {
	s.RemovedCheck = v
	return s
}

func (s *CreateCheckConfigRequest) SetResourceDirectoryAccountId(v int64) *CreateCheckConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateCheckConfigRequest) SetStartTime(v int32) *CreateCheckConfigRequest {
	s.StartTime = &v
	return s
}

func (s *CreateCheckConfigRequest) SetStartTimeSeconds(v int32) *CreateCheckConfigRequest {
	s.StartTimeSeconds = &v
	return s
}

func (s *CreateCheckConfigRequest) SetStrategyName(v string) *CreateCheckConfigRequest {
	s.StrategyName = &v
	return s
}

func (s *CreateCheckConfigRequest) SetSystemConfig(v bool) *CreateCheckConfigRequest {
	s.SystemConfig = &v
	return s
}

func (s *CreateCheckConfigRequest) SetType(v string) *CreateCheckConfigRequest {
	s.Type = &v
	return s
}

func (s *CreateCheckConfigRequest) SetVendors(v []*string) *CreateCheckConfigRequest {
	s.Vendors = v
	return s
}

func (s *CreateCheckConfigRequest) Validate() error {
	if s.AddedCheck != nil {
		for _, item := range s.AddedCheck {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ConfigRequirementIds != nil {
		if err := s.ConfigRequirementIds.Validate(); err != nil {
			return err
		}
	}
	if s.ConfigStandardIds != nil {
		if err := s.ConfigStandardIds.Validate(); err != nil {
			return err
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

type CreateCheckConfigRequestAddedCheck struct {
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

func (s CreateCheckConfigRequestAddedCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigRequestAddedCheck) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigRequestAddedCheck) GetCheckId() *int64 {
	return s.CheckId
}

func (s *CreateCheckConfigRequestAddedCheck) GetSectionId() *int64 {
	return s.SectionId
}

func (s *CreateCheckConfigRequestAddedCheck) SetCheckId(v int64) *CreateCheckConfigRequestAddedCheck {
	s.CheckId = &v
	return s
}

func (s *CreateCheckConfigRequestAddedCheck) SetSectionId(v int64) *CreateCheckConfigRequestAddedCheck {
	s.SectionId = &v
	return s
}

func (s *CreateCheckConfigRequestAddedCheck) Validate() error {
	return dara.Validate(s)
}

type CreateCheckConfigRequestConfigRequirementIds struct {
	// The regulation IDs to be added to the policy.
	//
	// example:
	//
	// [17,20,5,2,9]
	AddIds []*int64 `json:"AddIds,omitempty" xml:"AddIds,omitempty" type:"Repeated"`
	// The regulation IDs to be removed from the policy.
	//
	// example:
	//
	// [1,5,29,91]
	RemoveIds []*int64 `json:"RemoveIds,omitempty" xml:"RemoveIds,omitempty" type:"Repeated"`
}

func (s CreateCheckConfigRequestConfigRequirementIds) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigRequestConfigRequirementIds) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigRequestConfigRequirementIds) GetAddIds() []*int64 {
	return s.AddIds
}

func (s *CreateCheckConfigRequestConfigRequirementIds) GetRemoveIds() []*int64 {
	return s.RemoveIds
}

func (s *CreateCheckConfigRequestConfigRequirementIds) SetAddIds(v []*int64) *CreateCheckConfigRequestConfigRequirementIds {
	s.AddIds = v
	return s
}

func (s *CreateCheckConfigRequestConfigRequirementIds) SetRemoveIds(v []*int64) *CreateCheckConfigRequestConfigRequirementIds {
	s.RemoveIds = v
	return s
}

func (s *CreateCheckConfigRequestConfigRequirementIds) Validate() error {
	return dara.Validate(s)
}

type CreateCheckConfigRequestConfigStandardIds struct {
	// The standard IDs to be added to the policy.
	//
	// example:
	//
	// [17,20,5,2,9]
	AddIds []*int64 `json:"AddIds,omitempty" xml:"AddIds,omitempty" type:"Repeated"`
	// The standard IDs to be removed from the policy.
	//
	// example:
	//
	// [1,5,29,91]
	RemoveIds []*int64 `json:"RemoveIds,omitempty" xml:"RemoveIds,omitempty" type:"Repeated"`
}

func (s CreateCheckConfigRequestConfigStandardIds) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigRequestConfigStandardIds) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigRequestConfigStandardIds) GetAddIds() []*int64 {
	return s.AddIds
}

func (s *CreateCheckConfigRequestConfigStandardIds) GetRemoveIds() []*int64 {
	return s.RemoveIds
}

func (s *CreateCheckConfigRequestConfigStandardIds) SetAddIds(v []*int64) *CreateCheckConfigRequestConfigStandardIds {
	s.AddIds = v
	return s
}

func (s *CreateCheckConfigRequestConfigStandardIds) SetRemoveIds(v []*int64) *CreateCheckConfigRequestConfigStandardIds {
	s.RemoveIds = v
	return s
}

func (s *CreateCheckConfigRequestConfigStandardIds) Validate() error {
	return dara.Validate(s)
}

type CreateCheckConfigRequestRemovedCheck struct {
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

func (s CreateCheckConfigRequestRemovedCheck) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckConfigRequestRemovedCheck) GoString() string {
	return s.String()
}

func (s *CreateCheckConfigRequestRemovedCheck) GetCheckId() *int64 {
	return s.CheckId
}

func (s *CreateCheckConfigRequestRemovedCheck) GetSectionId() *int64 {
	return s.SectionId
}

func (s *CreateCheckConfigRequestRemovedCheck) SetCheckId(v int64) *CreateCheckConfigRequestRemovedCheck {
	s.CheckId = &v
	return s
}

func (s *CreateCheckConfigRequestRemovedCheck) SetSectionId(v int64) *CreateCheckConfigRequestRemovedCheck {
	s.SectionId = &v
	return s
}

func (s *CreateCheckConfigRequestRemovedCheck) Validate() error {
	return dara.Validate(s)
}
