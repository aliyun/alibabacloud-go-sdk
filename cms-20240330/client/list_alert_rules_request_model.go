// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleId(v string) *ListAlertRulesRequest
	GetAlertRuleId() *string
	SetBizSource(v string) *ListAlertRulesRequest
	GetBizSource() *string
	SetDatasourceType(v string) *ListAlertRulesRequest
	GetDatasourceType() *string
	SetDisplayNameKeyWord(v string) *ListAlertRulesRequest
	GetDisplayNameKeyWord() *string
	SetEnabled(v bool) *ListAlertRulesRequest
	GetEnabled() *bool
	SetLabelFilter(v *AlertRuleLabelFilter) *ListAlertRulesRequest
	GetLabelFilter() *AlertRuleLabelFilter
	SetMaxResults(v int32) *ListAlertRulesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRulesRequest
	GetNextToken() *string
	SetNotificationFilter(v *AlertRuleNotificationFilter) *ListAlertRulesRequest
	GetNotificationFilter() *AlertRuleNotificationFilter
	SetNotifyStrategyId(v string) *ListAlertRulesRequest
	GetNotifyStrategyId() *string
	SetObserveResourceGlobalScope(v bool) *ListAlertRulesRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *ListAlertRulesRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *ListAlertRulesRequest
	GetObserveResourceType() *string
	SetPageNumber(v int32) *ListAlertRulesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertRulesRequest
	GetPageSize() *int32
	SetPartitionKey(v string) *ListAlertRulesRequest
	GetPartitionKey() *string
	SetSeverityLevels(v string) *ListAlertRulesRequest
	GetSeverityLevels() *string
	SetStatus(v string) *ListAlertRulesRequest
	GetStatus() *string
	SetWorkspace(v string) *ListAlertRulesRequest
	GetWorkspace() *string
}

type ListAlertRulesRequest struct {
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
	LabelFilter *AlertRuleLabelFilter `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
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
	NotificationFilter *AlertRuleNotificationFilter `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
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

func (s ListAlertRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesRequest) GoString() string {
	return s.String()
}

func (s *ListAlertRulesRequest) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *ListAlertRulesRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *ListAlertRulesRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *ListAlertRulesRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *ListAlertRulesRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListAlertRulesRequest) GetLabelFilter() *AlertRuleLabelFilter {
	return s.LabelFilter
}

func (s *ListAlertRulesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRulesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRulesRequest) GetNotificationFilter() *AlertRuleNotificationFilter {
	return s.NotificationFilter
}

func (s *ListAlertRulesRequest) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *ListAlertRulesRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *ListAlertRulesRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *ListAlertRulesRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *ListAlertRulesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRulesRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *ListAlertRulesRequest) GetSeverityLevels() *string {
	return s.SeverityLevels
}

func (s *ListAlertRulesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAlertRulesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListAlertRulesRequest) SetAlertRuleId(v string) *ListAlertRulesRequest {
	s.AlertRuleId = &v
	return s
}

func (s *ListAlertRulesRequest) SetBizSource(v string) *ListAlertRulesRequest {
	s.BizSource = &v
	return s
}

func (s *ListAlertRulesRequest) SetDatasourceType(v string) *ListAlertRulesRequest {
	s.DatasourceType = &v
	return s
}

func (s *ListAlertRulesRequest) SetDisplayNameKeyWord(v string) *ListAlertRulesRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *ListAlertRulesRequest) SetEnabled(v bool) *ListAlertRulesRequest {
	s.Enabled = &v
	return s
}

func (s *ListAlertRulesRequest) SetLabelFilter(v *AlertRuleLabelFilter) *ListAlertRulesRequest {
	s.LabelFilter = v
	return s
}

func (s *ListAlertRulesRequest) SetMaxResults(v int32) *ListAlertRulesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRulesRequest) SetNextToken(v string) *ListAlertRulesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertRulesRequest) SetNotificationFilter(v *AlertRuleNotificationFilter) *ListAlertRulesRequest {
	s.NotificationFilter = v
	return s
}

func (s *ListAlertRulesRequest) SetNotifyStrategyId(v string) *ListAlertRulesRequest {
	s.NotifyStrategyId = &v
	return s
}

func (s *ListAlertRulesRequest) SetObserveResourceGlobalScope(v bool) *ListAlertRulesRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *ListAlertRulesRequest) SetObserveResourceInstanceId(v string) *ListAlertRulesRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *ListAlertRulesRequest) SetObserveResourceType(v string) *ListAlertRulesRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *ListAlertRulesRequest) SetPageNumber(v int32) *ListAlertRulesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRulesRequest) SetPageSize(v int32) *ListAlertRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListAlertRulesRequest) SetPartitionKey(v string) *ListAlertRulesRequest {
	s.PartitionKey = &v
	return s
}

func (s *ListAlertRulesRequest) SetSeverityLevels(v string) *ListAlertRulesRequest {
	s.SeverityLevels = &v
	return s
}

func (s *ListAlertRulesRequest) SetStatus(v string) *ListAlertRulesRequest {
	s.Status = &v
	return s
}

func (s *ListAlertRulesRequest) SetWorkspace(v string) *ListAlertRulesRequest {
	s.Workspace = &v
	return s
}

func (s *ListAlertRulesRequest) Validate() error {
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
