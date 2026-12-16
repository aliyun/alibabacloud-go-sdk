// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListAlertRulesResponseBodyPagingInfo) *ListAlertRulesResponseBody
	GetPagingInfo() *ListAlertRulesResponseBodyPagingInfo
	SetRequestId(v string) *ListAlertRulesResponseBody
	GetRequestId() *string
}

type ListAlertRulesResponseBody struct {
	// The pagination information.
	PagingInfo *ListAlertRulesResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID. You can use this ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// A6C6B486-E3A2-5D52-9E76-D938048****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAlertRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBody) GetPagingInfo() *ListAlertRulesResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListAlertRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertRulesResponseBody) SetPagingInfo(v *ListAlertRulesResponseBodyPagingInfo) *ListAlertRulesResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListAlertRulesResponseBody) SetRequestId(v string) *ListAlertRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertRulesResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfo struct {
	// The list of alert rules that meet the query conditions. You can pass the `Id` of a list item to [GetAlertRule](https://api.aliyun.com/document/dataworks-public/2024-05-18/GetAlertRule) to query details such as notification configurations.
	AlertRules []*ListAlertRulesResponseBodyPagingInfoAlertRules `json:"AlertRules,omitempty" xml:"AlertRules,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of alert rules that meet the query conditions.
	//
	// example:
	//
	// 5
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfo) GetAlertRules() []*ListAlertRulesResponseBodyPagingInfoAlertRules {
	return s.AlertRules
}

func (s *ListAlertRulesResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRulesResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRulesResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertRulesResponseBodyPagingInfo) SetAlertRules(v []*ListAlertRulesResponseBodyPagingInfoAlertRules) *ListAlertRulesResponseBodyPagingInfo {
	s.AlertRules = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfo) SetPageNumber(v int32) *ListAlertRulesResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfo) SetPageSize(v int32) *ListAlertRulesResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfo) SetTotalCount(v int32) *ListAlertRulesResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfo) Validate() error {
	if s.AlertRules != nil {
		for _, item := range s.AlertRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfoAlertRules struct {
	// Indicates whether the alert rule is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The ID of the custom rule.
	//
	// example:
	//
	// 22125
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the custom rule.
	//
	// example:
	//
	// error_test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The Alibaba Cloud UID of the owner of the custom rule.
	//
	// example:
	//
	// 1933790683****
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The condition that triggers the alert.
	TriggerCondition *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition `json:"TriggerCondition,omitempty" xml:"TriggerCondition,omitempty" type:"Struct"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRules) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRules) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) GetId() *int64 {
	return s.Id
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) GetName() *string {
	return s.Name
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) GetOwner() *string {
	return s.Owner
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) GetTriggerCondition() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition {
	return s.TriggerCondition
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) SetEnabled(v bool) *ListAlertRulesResponseBodyPagingInfoAlertRules {
	s.Enabled = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) SetId(v int64) *ListAlertRulesResponseBodyPagingInfoAlertRules {
	s.Id = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) SetName(v string) *ListAlertRulesResponseBodyPagingInfoAlertRules {
	s.Name = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) SetOwner(v string) *ListAlertRulesResponseBodyPagingInfoAlertRules {
	s.Owner = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) SetTriggerCondition(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) *ListAlertRulesResponseBodyPagingInfoAlertRules {
	s.TriggerCondition = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRules) Validate() error {
	if s.TriggerCondition != nil {
		if err := s.TriggerCondition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition struct {
	// The extension information. Some trigger conditions require configuration.
	Extension *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension `json:"Extension,omitempty" xml:"Extension,omitempty" type:"Struct"`
	// The monitored object.
	Target *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget `json:"Target,omitempty" xml:"Target,omitempty" type:"Struct"`
	// The type of the alert trigger. Valid values:
	//
	// - Finished: The instance is completed.
	//
	// - UnFinished: The instance is not completed.
	//
	// - Error: An error occurs on the instance.
	//
	// - CycleUnfinished: The instance cycle is not completed.
	//
	// - Timeout: The instance times out.
	//
	// - InstanceTransferComplete: The task-to-instance transfer is completed.
	//
	// - InstanceTransferFluctuate: The number of instances fluctuates.
	//
	// - ExhaustedError: An error still occurs after automatic reruns.
	//
	// - InstanceKeyword: The error instance contains a keyword.
	//
	// - InstanceErrorCount: The number of error instances.
	//
	// - InstanceErrorPercentage: The proportion of error instances.
	//
	// - ResourceGroupPercentage: The resource group utilization rate.
	//
	// - ResourceGroupWaitCount: The number of instances waiting for resources in the resource group.
	//
	// example:
	//
	// Error
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) GetExtension() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	return s.Extension
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) GetTarget() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget {
	return s.Target
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) GetType() *string {
	return s.Type
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) SetExtension(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition {
	s.Extension = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) SetTarget(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition {
	s.Target = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) SetType(v string) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition {
	s.Type = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerCondition) Validate() error {
	if s.Extension != nil {
		if err := s.Extension.Validate(); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension struct {
	// The settings for alerts when a cycle has not finished.
	CycleUnfinished *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished `json:"CycleUnfinished,omitempty" xml:"CycleUnfinished,omitempty" type:"Struct"`
	// The error alert configuration.
	Error *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError `json:"Error,omitempty" xml:"Error,omitempty" type:"Struct"`
	// The alert configuration for the number of error task instances.
	InstanceErrorCount *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount `json:"InstanceErrorCount,omitempty" xml:"InstanceErrorCount,omitempty" type:"Struct"`
	// The alert configuration for the proportion of error task instances.
	InstanceErrorPercentage *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage `json:"InstanceErrorPercentage,omitempty" xml:"InstanceErrorPercentage,omitempty" type:"Struct"`
	// The alert configuration for the fluctuation in the number of task-to-instance transfers.
	InstanceTransferFluctuate *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate `json:"InstanceTransferFluctuate,omitempty" xml:"InstanceTransferFluctuate,omitempty" type:"Struct"`
	// The timeout alert configuration.
	Timeout *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout `json:"Timeout,omitempty" xml:"Timeout,omitempty" type:"Struct"`
	// The settings for alerts when an instance has not finished.
	UnFinished *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished `json:"UnFinished,omitempty" xml:"UnFinished,omitempty" type:"Struct"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetCycleUnfinished() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished {
	return s.CycleUnfinished
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetError() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError {
	return s.Error
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetInstanceErrorCount() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount {
	return s.InstanceErrorCount
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetInstanceErrorPercentage() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage {
	return s.InstanceErrorPercentage
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetInstanceTransferFluctuate() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate {
	return s.InstanceTransferFluctuate
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetTimeout() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout {
	return s.Timeout
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) GetUnFinished() *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished {
	return s.UnFinished
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetCycleUnfinished(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.CycleUnfinished = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetError(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.Error = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetInstanceErrorCount(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.InstanceErrorCount = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetInstanceErrorPercentage(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.InstanceErrorPercentage = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetInstanceTransferFluctuate(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.InstanceTransferFluctuate = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetTimeout(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.Timeout = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) SetUnFinished(v *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension {
	s.UnFinished = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtension) Validate() error {
	if s.CycleUnfinished != nil {
		if err := s.CycleUnfinished.Validate(); err != nil {
			return err
		}
	}
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	if s.InstanceErrorCount != nil {
		if err := s.InstanceErrorCount.Validate(); err != nil {
			return err
		}
	}
	if s.InstanceErrorPercentage != nil {
		if err := s.InstanceErrorPercentage.Validate(); err != nil {
			return err
		}
	}
	if s.InstanceTransferFluctuate != nil {
		if err := s.InstanceTransferFluctuate.Validate(); err != nil {
			return err
		}
	}
	if s.Timeout != nil {
		if err := s.Timeout.Validate(); err != nil {
			return err
		}
	}
	if s.UnFinished != nil {
		if err := s.UnFinished.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished struct {
	// The list of cycle and time configurations.
	CycleAndTime []*ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime `json:"CycleAndTime,omitempty" xml:"CycleAndTime,omitempty" type:"Repeated"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) GetCycleAndTime() []*ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime {
	return s.CycleAndTime
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) SetCycleAndTime(v []*ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished {
	s.CycleAndTime = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinished) Validate() error {
	if s.CycleAndTime != nil {
		for _, item := range s.CycleAndTime {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime struct {
	// The cycle ID. Valid values: 1 to 288.
	//
	// example:
	//
	// 1
	CycleId *int32 `json:"CycleId,omitempty" xml:"CycleId,omitempty"`
	// The deadline for completion, in `hh:mm` format. Valid values for `hh`: 0 to 47. Valid values for `mm`: 0 to 59.
	//
	// example:
	//
	// 01:00
	Time *string `json:"Time,omitempty" xml:"Time,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) GetCycleId() *int32 {
	return s.CycleId
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) GetTime() *string {
	return s.Time
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) SetCycleId(v int32) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime {
	s.CycleId = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) SetTime(v string) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime {
	s.Time = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionCycleUnfinishedCycleAndTime) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError struct {
	// Specifies whether to generate an alert when an offline task is automatically rerun due to a failure.
	//
	// example:
	//
	// false
	AutoRerunAlertEnabled *bool `json:"AutoRerunAlertEnabled,omitempty" xml:"AutoRerunAlertEnabled,omitempty"`
	// The IDs of the real-time computing tasks to be monitored.
	StreamTaskIds []*int64 `json:"StreamTaskIds,omitempty" xml:"StreamTaskIds,omitempty" type:"Repeated"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) GetAutoRerunAlertEnabled() *bool {
	return s.AutoRerunAlertEnabled
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) GetStreamTaskIds() []*int64 {
	return s.StreamTaskIds
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) SetAutoRerunAlertEnabled(v bool) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError {
	s.AutoRerunAlertEnabled = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) SetStreamTaskIds(v []*int64) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError {
	s.StreamTaskIds = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionError) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount struct {
	// The number of error task instances. Valid values: 1 to 10000.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) GetCount() *int32 {
	return s.Count
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) SetCount(v int32) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount {
	s.Count = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorCount) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage struct {
	// The proportion of error instances. Valid values: 1 to 100.
	//
	// example:
	//
	// 10
	Percentage *int32 `json:"Percentage,omitempty" xml:"Percentage,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) GetPercentage() *int32 {
	return s.Percentage
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) SetPercentage(v int32) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage {
	s.Percentage = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceErrorPercentage) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate struct {
	// The percentage of fluctuation in task-to-instance transfers. Valid values: 1 to 100.
	//
	// example:
	//
	// 10
	Percentage *int32 `json:"Percentage,omitempty" xml:"Percentage,omitempty"`
	// The type of fluctuation in task-to-instance transfers. Valid values:
	//
	// - abs: Absolute value.
	//
	// - increase: Increase.
	//
	// - decrease: Decrease.
	//
	// example:
	//
	// abs
	Trend *string `json:"Trend,omitempty" xml:"Trend,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) GetPercentage() *int32 {
	return s.Percentage
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) GetTrend() *string {
	return s.Trend
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) SetPercentage(v int32) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate {
	s.Percentage = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) SetTrend(v string) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate {
	s.Trend = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionInstanceTransferFluctuate) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout struct {
	// The timeout period. Unit: minutes.
	//
	// example:
	//
	// 10
	TimeoutInMinutes *int32 `json:"TimeoutInMinutes,omitempty" xml:"TimeoutInMinutes,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) GetTimeoutInMinutes() *int32 {
	return s.TimeoutInMinutes
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) SetTimeoutInMinutes(v int32) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout {
	s.TimeoutInMinutes = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionTimeout) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished struct {
	// The deadline for completion, in `hh:mm` format. Valid values for `hh`: 0 to 47. Valid values for `mm`: 0 to 59.
	//
	// example:
	//
	// 12:00
	UnFinishedTime *string `json:"UnFinishedTime,omitempty" xml:"UnFinishedTime,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) GetUnFinishedTime() *string {
	return s.UnFinishedTime
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) SetUnFinishedTime(v string) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished {
	s.UnFinishedTime = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionExtensionUnFinished) Validate() error {
	return dara.Validate(s)
}

type ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget struct {
	// The whitelist of monitored nodes.
	AllowTasks []*int64 `json:"AllowTasks,omitempty" xml:"AllowTasks,omitempty" type:"Repeated"`
	// The IDs of the monitored objects.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The monitored object type. Valid values:
	//
	// - Task: Node.
	//
	// - Baseline: Baseline.
	//
	// - Project: Workspace.
	//
	// - BizProcess: Business flow.
	//
	// example:
	//
	// Task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) GetAllowTasks() []*int64 {
	return s.AllowTasks
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) GetIds() []*int64 {
	return s.Ids
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) GetType() *string {
	return s.Type
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) SetAllowTasks(v []*int64) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget {
	s.AllowTasks = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) SetIds(v []*int64) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget {
	s.Ids = v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) SetType(v string) *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget {
	s.Type = &v
	return s
}

func (s *ListAlertRulesResponseBodyPagingInfoAlertRulesTriggerConditionTarget) Validate() error {
	return dara.Validate(s)
}
