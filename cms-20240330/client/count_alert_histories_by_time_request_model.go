// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByTimeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CountAlertHistoriesByTimeRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *CountAlertHistoriesByTimeRequest
	GetBizSource() *string
	SetDisplayNameKeyWord(v string) *CountAlertHistoriesByTimeRequest
	GetDisplayNameKeyWord() *string
	SetInstanceKey(v string) *CountAlertHistoriesByTimeRequest
	GetInstanceKey() *string
	SetInterval(v int32) *CountAlertHistoriesByTimeRequest
	GetInterval() *int32
	SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertHistoriesByTimeRequest
	GetLabelFilter() *AlertRuleLabelFilter
	SetLatestLevel(v string) *CountAlertHistoriesByTimeRequest
	GetLatestLevel() *string
	SetMaxLevel(v string) *CountAlertHistoriesByTimeRequest
	GetMaxLevel() *string
	SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertHistoriesByTimeRequest
	GetNotificationFilter() *AlertRuleNotificationFilter
	SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByTimeRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertHistoriesByTimeRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertHistoriesByTimeRequest
	GetObserveResourceType() *string
	SetStartTimeFrom(v int64) *CountAlertHistoriesByTimeRequest
	GetStartTimeFrom() *int64
	SetStartTimeTo(v int64) *CountAlertHistoriesByTimeRequest
	GetStartTimeTo() *int64
	SetStatus(v string) *CountAlertHistoriesByTimeRequest
	GetStatus() *string
	SetSubGroupByField(v string) *CountAlertHistoriesByTimeRequest
	GetSubGroupByField() *string
	SetWorkspace(v string) *CountAlertHistoriesByTimeRequest
	GetWorkspace() *string
}

type CountAlertHistoriesByTimeRequest struct {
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
	LabelFilter *AlertRuleLabelFilter `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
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
	NotificationFilter *AlertRuleNotificationFilter `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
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

func (s CountAlertHistoriesByTimeRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByTimeRequest) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByTimeRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CountAlertHistoriesByTimeRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertHistoriesByTimeRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertHistoriesByTimeRequest) GetInstanceKey() *string {
	return s.InstanceKey
}

func (s *CountAlertHistoriesByTimeRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *CountAlertHistoriesByTimeRequest) GetLabelFilter() *AlertRuleLabelFilter {
	return s.LabelFilter
}

func (s *CountAlertHistoriesByTimeRequest) GetLatestLevel() *string {
	return s.LatestLevel
}

func (s *CountAlertHistoriesByTimeRequest) GetMaxLevel() *string {
	return s.MaxLevel
}

func (s *CountAlertHistoriesByTimeRequest) GetNotificationFilter() *AlertRuleNotificationFilter {
	return s.NotificationFilter
}

func (s *CountAlertHistoriesByTimeRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertHistoriesByTimeRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertHistoriesByTimeRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertHistoriesByTimeRequest) GetStartTimeFrom() *int64 {
	return s.StartTimeFrom
}

func (s *CountAlertHistoriesByTimeRequest) GetStartTimeTo() *int64 {
	return s.StartTimeTo
}

func (s *CountAlertHistoriesByTimeRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertHistoriesByTimeRequest) GetSubGroupByField() *string {
	return s.SubGroupByField
}

func (s *CountAlertHistoriesByTimeRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertHistoriesByTimeRequest) SetAlertRuleId(v string) *CountAlertHistoriesByTimeRequest {
	s.AlertRuleId = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetBizSource(v string) *CountAlertHistoriesByTimeRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetDisplayNameKeyWord(v string) *CountAlertHistoriesByTimeRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetInstanceKey(v string) *CountAlertHistoriesByTimeRequest {
	s.InstanceKey = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetInterval(v int32) *CountAlertHistoriesByTimeRequest {
	s.Interval = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertHistoriesByTimeRequest {
	s.LabelFilter = v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetLatestLevel(v string) *CountAlertHistoriesByTimeRequest {
	s.LatestLevel = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetMaxLevel(v string) *CountAlertHistoriesByTimeRequest {
	s.MaxLevel = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertHistoriesByTimeRequest {
	s.NotificationFilter = v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByTimeRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetObserveResourceInstanceId(v string) *CountAlertHistoriesByTimeRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetObserveResourceType(v string) *CountAlertHistoriesByTimeRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetStartTimeFrom(v int64) *CountAlertHistoriesByTimeRequest {
	s.StartTimeFrom = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetStartTimeTo(v int64) *CountAlertHistoriesByTimeRequest {
	s.StartTimeTo = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetStatus(v string) *CountAlertHistoriesByTimeRequest {
	s.Status = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetSubGroupByField(v string) *CountAlertHistoriesByTimeRequest {
	s.SubGroupByField = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) SetWorkspace(v string) *CountAlertHistoriesByTimeRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertHistoriesByTimeRequest) Validate() error {
	if s.LabelFilter != nil {
		if err := s.LabelFilter.Validate(); err != nil {
			return err
		}
	}
	if s.NotificationFilter != nil {
		if err := s.NotificationFilter.Validate(); err != nil {
			return err
		}
	}
	return nil
}
