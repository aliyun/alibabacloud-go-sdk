// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByTimeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetBizSource() *string
	SetDisplayNameKeyWord(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetDisplayNameKeyWord() *string
	SetInstanceKey(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetInstanceKey() *string
	SetInterval(v int32) *CountAlertHistoriesByTimeShrinkRequest
	GetInterval() *int32
	SetLabelFilterShrink(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetLabelFilterShrink() *string
	SetLatestLevel(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetLatestLevel() *string
	SetMaxLevel(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetMaxLevel() *string
	SetNotificationFilterShrink(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetNotificationFilterShrink() *string
	SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByTimeShrinkRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetObserveResourceType() *string
	SetStartTimeFrom(v int64) *CountAlertHistoriesByTimeShrinkRequest
	GetStartTimeFrom() *int64
	SetStartTimeTo(v int64) *CountAlertHistoriesByTimeShrinkRequest
	GetStartTimeTo() *int64
	SetStatus(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetStatus() *string
	SetSubGroupByField(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetSubGroupByField() *string
	SetWorkspace(v string) *CountAlertHistoriesByTimeShrinkRequest
	GetWorkspace() *string
}

type CountAlertHistoriesByTimeShrinkRequest struct {
	// The ID of the alert rule used to filter the history of a specific rule.
	//
	// example:
	//
	// rule-abc123
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// The business source, such as CI for CloudInsight.
	//
	// example:
	//
	// ecs
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// The keyword used to filter the display name of the alert rule.
	//
	// example:
	//
	// Monitoring topic
	DisplayNameKeyWord *string `json:"displayNameKeyWord,omitempty" xml:"displayNameKeyWord,omitempty"`
	// The unique identifier of the alert object.
	//
	// example:
	//
	// i-bp1234567890abcdef
	InstanceKey *string `json:"instanceKey,omitempty" xml:"instanceKey,omitempty"`
	// The statistical time interval, in seconds. Default value: 300.
	//
	// example:
	//
	// 300
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The label filter conditions.
	LabelFilterShrink *string `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
	// The latest alert level of the alert records.
	//
	// example:
	//
	// WARNING
	LatestLevel *string `json:"latestLevel,omitempty" xml:"latestLevel,omitempty"`
	// The maximum alert level of the alert records.
	//
	// example:
	//
	// CRITICAL
	MaxLevel *string `json:"maxLevel,omitempty" xml:"maxLevel,omitempty"`
	// The filter used for the alert rule list. Only rules that contain at least one Notification Recipient specified in notifyTargets are included in the result list.
	NotificationFilterShrink *string `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
	// The filtering method for the monitored resource scope. If you set this parameter to `true`, only alert records in the global monitoring scope are counted, and instance IDs are ignored. If you set this parameter to `false`, alert records are filtered by instance ID. In this case, you must also specify `observeResourceInstanceId`. Alert records triggered by global rules that meet the instance conditions are also counted.
	ObserveResourceGlobalScope *bool `json:"observeResourceGlobalScope,omitempty" xml:"observeResourceGlobalScope,omitempty"`
	// The ID of the monitored resource instance used to filter the alert history. Separate multiple IDs with commas (,). The system matches any of the specified instances. When you specify instance IDs, you must explicitly specify `observeResourceGlobalScope`. If `observeResourceGlobalScope` is set to `false`, the system filters by instance. If it is set to `true`, the system ignores the instance IDs.
	//
	// example:
	//
	// demoapp001@demo
	ObserveResourceInstanceId *string `json:"observeResourceInstanceId,omitempty" xml:"observeResourceInstanceId,omitempty"`
	// The identifier of the monitored resource type used to filter the alert history. For example, `apm.service` indicates the application monitoring service.
	//
	// example:
	//
	// apm.service
	ObserveResourceType *string `json:"observeResourceType,omitempty" xml:"observeResourceType,omitempty"`
	// The start timestamp of the alert start time range, in milliseconds. Example: 1739866071668. If you do not specify this parameter, the default value is the time one hour ago.
	//
	// example:
	//
	// 1739866071668
	StartTimeFrom *int64 `json:"startTimeFrom,omitempty" xml:"startTimeFrom,omitempty"`
	// The end timestamp of the alert start time range, in milliseconds. Example: 1739866071668. If you do not specify this parameter, the default value is the current time.
	//
	// example:
	//
	// 1739866071668
	StartTimeTo *int64 `json:"startTimeTo,omitempty" xml:"startTimeTo,omitempty"`
	// The status used to filter the alert history.
	//
	// example:
	//
	// OK
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The name of the sub-grouping query field. If you specify this parameter, you can group and count the results by this field.
	//
	// example:
	//
	// level
	SubGroupByField *string `json:"subGroupByField,omitempty" xml:"subGroupByField,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CountAlertHistoriesByTimeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByTimeShrinkRequest) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetInstanceKey() *string {
	return s.InstanceKey
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetLabelFilterShrink() *string {
	return s.LabelFilterShrink
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetLatestLevel() *string {
	return s.LatestLevel
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetMaxLevel() *string {
	return s.MaxLevel
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetNotificationFilterShrink() *string {
	return s.NotificationFilterShrink
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetStartTimeFrom() *int64 {
	return s.StartTimeFrom
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetStartTimeTo() *int64 {
	return s.StartTimeTo
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetSubGroupByField() *string {
	return s.SubGroupByField
}

func (s *CountAlertHistoriesByTimeShrinkRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetAlertRuleId(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.AlertRuleId = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetBizSource(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetDisplayNameKeyWord(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetInstanceKey(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.InstanceKey = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetInterval(v int32) *CountAlertHistoriesByTimeShrinkRequest {
	s.Interval = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetLabelFilterShrink(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.LabelFilterShrink = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetLatestLevel(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.LatestLevel = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetMaxLevel(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.MaxLevel = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetNotificationFilterShrink(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.NotificationFilterShrink = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByTimeShrinkRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetObserveResourceInstanceId(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetObserveResourceType(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetStartTimeFrom(v int64) *CountAlertHistoriesByTimeShrinkRequest {
	s.StartTimeFrom = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetStartTimeTo(v int64) *CountAlertHistoriesByTimeShrinkRequest {
	s.StartTimeTo = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetStatus(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.Status = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetSubGroupByField(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.SubGroupByField = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) SetWorkspace(v string) *CountAlertHistoriesByTimeShrinkRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertHistoriesByTimeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
