// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByFieldsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetBizSource() *string
	SetDisplayNameKeyWord(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetDisplayNameKeyWord() *string
	SetFieldListShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetFieldListShrink() *string
	SetInstanceKey(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetInstanceKey() *string
	SetLabelFilterShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetLabelFilterShrink() *string
	SetLatestLevel(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetLatestLevel() *string
	SetMaxLevel(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetMaxLevel() *string
	SetNotificationFilterShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetNotificationFilterShrink() *string
	SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByFieldsShrinkRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetObserveResourceType() *string
	SetStartTimeFrom(v int64) *CountAlertHistoriesByFieldsShrinkRequest
	GetStartTimeFrom() *int64
	SetStartTimeTo(v int64) *CountAlertHistoriesByFieldsShrinkRequest
	GetStartTimeTo() *int64
	SetStatus(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetStatus() *string
	SetWorkspace(v string) *CountAlertHistoriesByFieldsShrinkRequest
	GetWorkspace() *string
}

type CountAlertHistoriesByFieldsShrinkRequest struct {
	// The ID of the alert rule used to filter alert history records.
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
	// The keyword in the display name of the alert rule.
	//
	// example:
	//
	// High CPU load
	DisplayNameKeyWord *string `json:"displayNameKeyWord,omitempty" xml:"displayNameKeyWord,omitempty"`
	// The names of the fields used for aggregation. Supported fields:
	//
	// maxLevel, latestLevel, bizSource, status, and workspace.
	FieldListShrink *string `json:"fieldList,omitempty" xml:"fieldList,omitempty"`
	// The unique identifier of the alerted object.
	//
	// example:
	//
	// i-bp1234567890abcdef
	InstanceKey *string `json:"instanceKey,omitempty" xml:"instanceKey,omitempty"`
	// The label filter conditions.
	LabelFilterShrink *string `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
	// The latest alert level of the alert history records.
	//
	// example:
	//
	// WARNING
	LatestLevel *string `json:"latestLevel,omitempty" xml:"latestLevel,omitempty"`
	// The maximum alert level of the alert history records.
	//
	// example:
	//
	// CRITICAL
	MaxLevel *string `json:"maxLevel,omitempty" xml:"maxLevel,omitempty"`
	// The notification filter used to filter the alert rule list. Only rules that contain at least one Notification Recipient specified in notifyTargets are included in the result list.
	NotificationFilterShrink *string `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
	// Specifies whether to filter alert history records based on the global monitoring scope. Valid values:
	//
	// - true: Counts only alert history records within the global monitoring scope and ignores observeResourceInstanceId.
	//
	// - false: Filters by instance. You must also specify observeResourceInstanceId. When you specify an instance ID, you must explicitly pass this parameter.
	ObserveResourceGlobalScope *bool `json:"observeResourceGlobalScope,omitempty" xml:"observeResourceGlobalScope,omitempty"`
	// The IDs of the resource instances used to filter alert history records. Separate multiple IDs with commas (,). When you specify this parameter, you must explicitly specify observeResourceGlobalScope. If observeResourceGlobalScope is set to false, the records are filtered by instance. If observeResourceGlobalScope is set to true, this parameter is ignored.
	//
	// example:
	//
	// demoapp123@demo
	ObserveResourceInstanceId *string `json:"observeResourceInstanceId,omitempty" xml:"observeResourceInstanceId,omitempty"`
	// The type of the observable resource used to filter alert history records. For example, apm.service indicates the application monitoring service.
	//
	// example:
	//
	// apm.service
	ObserveResourceType *string `json:"observeResourceType,omitempty" xml:"observeResourceType,omitempty"`
	// The start timestamp of the alert start time range, in milliseconds. Example: 1739866071668. If you do not specify this parameter, the default value is 30 days ago.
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
	// The status used to filter alert history records.
	//
	// example:
	//
	// ALARM
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// test2
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CountAlertHistoriesByFieldsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByFieldsShrinkRequest) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetFieldListShrink() *string {
	return s.FieldListShrink
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetInstanceKey() *string {
	return s.InstanceKey
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetLabelFilterShrink() *string {
	return s.LabelFilterShrink
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetLatestLevel() *string {
	return s.LatestLevel
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetMaxLevel() *string {
	return s.MaxLevel
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetNotificationFilterShrink() *string {
	return s.NotificationFilterShrink
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetStartTimeFrom() *int64 {
	return s.StartTimeFrom
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetStartTimeTo() *int64 {
	return s.StartTimeTo
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetAlertRuleId(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.AlertRuleId = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetBizSource(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetDisplayNameKeyWord(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetFieldListShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.FieldListShrink = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetInstanceKey(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.InstanceKey = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetLabelFilterShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.LabelFilterShrink = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetLatestLevel(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.LatestLevel = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetMaxLevel(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.MaxLevel = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetNotificationFilterShrink(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.NotificationFilterShrink = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByFieldsShrinkRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetObserveResourceInstanceId(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetObserveResourceType(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetStartTimeFrom(v int64) *CountAlertHistoriesByFieldsShrinkRequest {
	s.StartTimeFrom = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetStartTimeTo(v int64) *CountAlertHistoriesByFieldsShrinkRequest {
	s.StartTimeTo = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetStatus(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.Status = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) SetWorkspace(v string) *CountAlertHistoriesByFieldsShrinkRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertHistoriesByFieldsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
