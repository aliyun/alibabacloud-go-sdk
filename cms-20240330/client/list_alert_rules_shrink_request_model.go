// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRulesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *ListAlertRulesShrinkRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *ListAlertRulesShrinkRequest
	GetBizSource() *string
	SetDatasourceType(v string) *ListAlertRulesShrinkRequest
	GetDatasourceType() *string
	SetDisplayNameKeyWord(v string) *ListAlertRulesShrinkRequest
	GetDisplayNameKeyWord() *string
	SetEnabled(v bool) *ListAlertRulesShrinkRequest
	GetEnabled() *bool
	SetLabelFilterShrink(v string) *ListAlertRulesShrinkRequest
	GetLabelFilterShrink() *string
	SetMaxResults(v int32) *ListAlertRulesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRulesShrinkRequest
	GetNextToken() *string
	SetNotificationFilterShrink(v string) *ListAlertRulesShrinkRequest
	GetNotificationFilterShrink() *string
	SetNotifyStrategyId(v string) *ListAlertRulesShrinkRequest
	GetNotifyStrategyId() *string
	SetObserveResourceGlobalScope(v bool) *ListAlertRulesShrinkRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *ListAlertRulesShrinkRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *ListAlertRulesShrinkRequest
	GetObserveResourceType() *string
	SetPageNumber(v int32) *ListAlertRulesShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertRulesShrinkRequest
	GetPageSize() *int32
	SetPartitionKey(v string) *ListAlertRulesShrinkRequest
	GetPartitionKey() *string
	SetSeverityLevels(v string) *ListAlertRulesShrinkRequest
	GetSeverityLevels() *string
	SetStatus(v string) *ListAlertRulesShrinkRequest
	GetStatus() *string
	SetWorkspace(v string) *ListAlertRulesShrinkRequest
	GetWorkspace() *string
}

type ListAlertRulesShrinkRequest struct {
	// The UUID of the alert rule.
	//
	// example:
	//
	// ac36a3f3-25b7-470a-82ba-01278bb6ede0
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// The business source, which indicates the monitoring type.
	//
	// example:
	//
	// application_insights
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// The data source type used to filter alert rules, such as CMS_BASIC_DS for the CloudMonitor basic monitoring data source or PROMETHEUS_DS for the Prometheus data source.
	//
	// example:
	//
	// CMS_BASIC_DS
	DatasourceType *string `json:"datasourceType,omitempty" xml:"datasourceType,omitempty"`
	// The keyword contained in the display name of the alert rule.
	//
	// example:
	//
	// demo
	DisplayNameKeyWord *string `json:"displayNameKeyWord,omitempty" xml:"displayNameKeyWord,omitempty"`
	// Specifies whether the alert rule is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The labels used to filter alert rules.
	LabelFilterShrink *string `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
	// The maximum number of entries to return.
	//
	// example:
	//
	// 2
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// 2-2f28-415d-ac79-73b40694bc71
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The notification recipients used to filter alert rules.
	NotificationFilterShrink *string `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
	// The ID of the associated notification policy used to filter alert rules. This matches the ID of the first notification policy in the send.notifyStrategies configuration of the alert rule.
	//
	// example:
	//
	// old-strategy
	NotifyStrategyId *string `json:"notifyStrategyId,omitempty" xml:"notifyStrategyId,omitempty"`
	// Specifies whether to filter by the global scope of the monitored resources. A value of true indicates that the alert rule applies to all resources of the specified type in the account and region. A value of false indicates that the alert rule does not apply to all resources. If observeResourceInstanceId is specified, the API queries non-global scopes, and this parameter is overridden to false even if true is passed.
	ObserveResourceGlobalScope *bool `json:"observeResourceGlobalScope,omitempty" xml:"observeResourceGlobalScope,omitempty"`
	// The monitored resource instance or observation group ID used to filter alert rules. Only non-global rules are returned, and the resource ID list of the rule must contain this ID. For observation groups synchronized from CloudMonitor 1.0, the original group ID is also matched.
	//
	// example:
	//
	// og-61fd2e3d2ef140db
	ObserveResourceInstanceId *string `json:"observeResourceInstanceId,omitempty" xml:"observeResourceInstanceId,omitempty"`
	// The monitored resource or entity type associated with the alert rule, used for filtering. Examples include acs.ecs.instance for ECS instances and apm.service for APM services.
	//
	// example:
	//
	// apm.service
	ObserveResourceType *string `json:"observeResourceType,omitempty" xml:"observeResourceType,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tenant partition key used to filter alert rules. The partition key is the QwenCloud UID, which is different from the workspace identifier.
	//
	// example:
	//
	// partition-1
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
	// The alert severity levels configured for the rule, used for filtering. Separate multiple levels with commas (,). The values are case-insensitive, and rules matching any specified level are returned. Valid values: CRITICAL, ERROR, WARNING, and INFO. If this parameter is not specified or is left empty, rules are not filtered by severity level. Unrecognized levels return a parameter error.
	//
	// example:
	//
	// CRITICAL,ERROR
	SeverityLevels *string `json:"severityLevels,omitempty" xml:"severityLevels,omitempty"`
	// The status used to filter alert rules.
	//
	// example:
	//
	// Alarm
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The workspace used to filter alert rules.
	//
	// example:
	//
	// default-cms-<userId>-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListAlertRulesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListAlertRulesShrinkRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *ListAlertRulesShrinkRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *ListAlertRulesShrinkRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *ListAlertRulesShrinkRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *ListAlertRulesShrinkRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListAlertRulesShrinkRequest) GetLabelFilterShrink() *string {
	return s.LabelFilterShrink
}

func (s *ListAlertRulesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRulesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRulesShrinkRequest) GetNotificationFilterShrink() *string {
	return s.NotificationFilterShrink
}

func (s *ListAlertRulesShrinkRequest) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *ListAlertRulesShrinkRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *ListAlertRulesShrinkRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *ListAlertRulesShrinkRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *ListAlertRulesShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRulesShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRulesShrinkRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *ListAlertRulesShrinkRequest) GetSeverityLevels() *string {
	return s.SeverityLevels
}

func (s *ListAlertRulesShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAlertRulesShrinkRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListAlertRulesShrinkRequest) SetAlertRuleId(v string) *ListAlertRulesShrinkRequest {
	s.AlertRuleId = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetBizSource(v string) *ListAlertRulesShrinkRequest {
	s.BizSource = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetDatasourceType(v string) *ListAlertRulesShrinkRequest {
	s.DatasourceType = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetDisplayNameKeyWord(v string) *ListAlertRulesShrinkRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetEnabled(v bool) *ListAlertRulesShrinkRequest {
	s.Enabled = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetLabelFilterShrink(v string) *ListAlertRulesShrinkRequest {
	s.LabelFilterShrink = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetMaxResults(v int32) *ListAlertRulesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetNextToken(v string) *ListAlertRulesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetNotificationFilterShrink(v string) *ListAlertRulesShrinkRequest {
	s.NotificationFilterShrink = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetNotifyStrategyId(v string) *ListAlertRulesShrinkRequest {
	s.NotifyStrategyId = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetObserveResourceGlobalScope(v bool) *ListAlertRulesShrinkRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetObserveResourceInstanceId(v string) *ListAlertRulesShrinkRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetObserveResourceType(v string) *ListAlertRulesShrinkRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetPageNumber(v int32) *ListAlertRulesShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetPageSize(v int32) *ListAlertRulesShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetPartitionKey(v string) *ListAlertRulesShrinkRequest {
	s.PartitionKey = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetSeverityLevels(v string) *ListAlertRulesShrinkRequest {
	s.SeverityLevels = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetStatus(v string) *ListAlertRulesShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) SetWorkspace(v string) *ListAlertRulesShrinkRequest {
	s.Workspace = &v
	return s
}

func (s *ListAlertRulesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
