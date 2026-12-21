// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByFieldsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *CountAlertHistoriesByFieldsRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *CountAlertHistoriesByFieldsRequest
	GetBizSource() *string
	SetDisplayNameKeyWord(v string) *CountAlertHistoriesByFieldsRequest
	GetDisplayNameKeyWord() *string
	SetFieldList(v []*string) *CountAlertHistoriesByFieldsRequest
	GetFieldList() []*string
	SetInstanceKey(v string) *CountAlertHistoriesByFieldsRequest
	GetInstanceKey() *string
	SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertHistoriesByFieldsRequest
	GetLabelFilter() *AlertRuleLabelFilter
	SetLatestLevel(v string) *CountAlertHistoriesByFieldsRequest
	GetLatestLevel() *string
	SetMaxLevel(v string) *CountAlertHistoriesByFieldsRequest
	GetMaxLevel() *string
	SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertHistoriesByFieldsRequest
	GetNotificationFilter() *AlertRuleNotificationFilter
	SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByFieldsRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertHistoriesByFieldsRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertHistoriesByFieldsRequest
	GetObserveResourceType() *string
	SetStartTimeFrom(v int64) *CountAlertHistoriesByFieldsRequest
	GetStartTimeFrom() *int64
	SetStartTimeTo(v int64) *CountAlertHistoriesByFieldsRequest
	GetStartTimeTo() *int64
	SetStatus(v string) *CountAlertHistoriesByFieldsRequest
	GetStatus() *string
	SetWorkspace(v string) *CountAlertHistoriesByFieldsRequest
	GetWorkspace() *string
}

type CountAlertHistoriesByFieldsRequest struct {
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
	FieldList []*string `json:"fieldList,omitempty" xml:"fieldList,omitempty" type:"Repeated"`
	// The unique identifier of the alerted object.
	//
	// example:
	//
	// i-bp1234567890abcdef
	InstanceKey *string `json:"instanceKey,omitempty" xml:"instanceKey,omitempty"`
	// The label filter conditions.
	LabelFilter *AlertRuleLabelFilter `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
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
	NotificationFilter *AlertRuleNotificationFilter `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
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

func (s CountAlertHistoriesByFieldsRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByFieldsRequest) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByFieldsRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *CountAlertHistoriesByFieldsRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertHistoriesByFieldsRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertHistoriesByFieldsRequest) GetFieldList() []*string {
	return s.FieldList
}

func (s *CountAlertHistoriesByFieldsRequest) GetInstanceKey() *string {
	return s.InstanceKey
}

func (s *CountAlertHistoriesByFieldsRequest) GetLabelFilter() *AlertRuleLabelFilter {
	return s.LabelFilter
}

func (s *CountAlertHistoriesByFieldsRequest) GetLatestLevel() *string {
	return s.LatestLevel
}

func (s *CountAlertHistoriesByFieldsRequest) GetMaxLevel() *string {
	return s.MaxLevel
}

func (s *CountAlertHistoriesByFieldsRequest) GetNotificationFilter() *AlertRuleNotificationFilter {
	return s.NotificationFilter
}

func (s *CountAlertHistoriesByFieldsRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertHistoriesByFieldsRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertHistoriesByFieldsRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertHistoriesByFieldsRequest) GetStartTimeFrom() *int64 {
	return s.StartTimeFrom
}

func (s *CountAlertHistoriesByFieldsRequest) GetStartTimeTo() *int64 {
	return s.StartTimeTo
}

func (s *CountAlertHistoriesByFieldsRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertHistoriesByFieldsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertHistoriesByFieldsRequest) SetAlertRuleId(v string) *CountAlertHistoriesByFieldsRequest {
	s.AlertRuleId = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetBizSource(v string) *CountAlertHistoriesByFieldsRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetDisplayNameKeyWord(v string) *CountAlertHistoriesByFieldsRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetFieldList(v []*string) *CountAlertHistoriesByFieldsRequest {
	s.FieldList = v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetInstanceKey(v string) *CountAlertHistoriesByFieldsRequest {
	s.InstanceKey = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertHistoriesByFieldsRequest {
	s.LabelFilter = v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetLatestLevel(v string) *CountAlertHistoriesByFieldsRequest {
	s.LatestLevel = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetMaxLevel(v string) *CountAlertHistoriesByFieldsRequest {
	s.MaxLevel = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertHistoriesByFieldsRequest {
	s.NotificationFilter = v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetObserveResourceGlobalScope(v bool) *CountAlertHistoriesByFieldsRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetObserveResourceInstanceId(v string) *CountAlertHistoriesByFieldsRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetObserveResourceType(v string) *CountAlertHistoriesByFieldsRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetStartTimeFrom(v int64) *CountAlertHistoriesByFieldsRequest {
	s.StartTimeFrom = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetStartTimeTo(v int64) *CountAlertHistoriesByFieldsRequest {
	s.StartTimeTo = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetStatus(v string) *CountAlertHistoriesByFieldsRequest {
	s.Status = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) SetWorkspace(v string) *CountAlertHistoriesByFieldsRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertHistoriesByFieldsRequest) Validate() error {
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
