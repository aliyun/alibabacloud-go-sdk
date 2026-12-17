// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAlertMetricsResponseBodyData) *ListAlertMetricsResponseBody
	GetData() []*ListAlertMetricsResponseBodyData
	SetMaxResults(v int32) *ListAlertMetricsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertMetricsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAlertMetricsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAlertMetricsResponseBody
	GetTotalCount() *int32
}

type ListAlertMetricsResponseBody struct {
	// The list of alert metrics.
	Data []*ListAlertMetricsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 30
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// 2-1a2b-4cd5-8ef0-123456789abc
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 264C3E89-BE6E-5F82-A484-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 66
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAlertMetricsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertMetricsResponseBody) GetData() []*ListAlertMetricsResponseBodyData {
	return s.Data
}

func (s *ListAlertMetricsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertMetricsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertMetricsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertMetricsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertMetricsResponseBody) SetData(v []*ListAlertMetricsResponseBodyData) *ListAlertMetricsResponseBody {
	s.Data = v
	return s
}

func (s *ListAlertMetricsResponseBody) SetMaxResults(v int32) *ListAlertMetricsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertMetricsResponseBody) SetNextToken(v string) *ListAlertMetricsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertMetricsResponseBody) SetRequestId(v string) *ListAlertMetricsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertMetricsResponseBody) SetTotalCount(v int32) *ListAlertMetricsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAlertMetricsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAlertMetricsResponseBodyData struct {
	// The pre-filled level for the alert rule.
	//
	// example:
	//
	// CRITICAL
	AlertLevel *string `json:"alertLevel,omitempty" xml:"alertLevel,omitempty"`
	// The Chinese message template for the alert, which allows the frontend to pre-fill the message field when creating a rule.
	//
	// example:
	//
	// CPU使用率超过{param} %
	AlertMessageCn *string `json:"alertMessageCn,omitempty" xml:"alertMessageCn,omitempty"`
	// The English message template for the alert, which allows the frontend to pre-fill the message field when creating a rule.
	//
	// example:
	//
	// CPU usage exceeds {param}%
	AlertMessageEn *string `json:"alertMessageEn,omitempty" xml:"alertMessageEn,omitempty"`
	// The unique key of the metric.
	//
	// example:
	//
	// cpu.usage
	AlertMetricId *string `json:"alertMetricId,omitempty" xml:"alertMetricId,omitempty"`
	// The unit used to describe the underlying data.
	//
	// example:
	//
	// seconds
	BaseUnit *string `json:"baseUnit,omitempty" xml:"baseUnit,omitempty"`
	// The Chinese display name.
	//
	// example:
	//
	// CPU使用率
	DisplayNameCn *string `json:"displayNameCn,omitempty" xml:"displayNameCn,omitempty"`
	// The English display name.
	//
	// example:
	//
	// CPU Usage
	DisplayNameEn *string `json:"displayNameEn,omitempty" xml:"displayNameEn,omitempty"`
	// The Chinese condition description of the alert rule. The referenced param is rendered by the frontend as a user-fillable field.
	//
	// example:
	//
	// 当CPU使用率大于{param}时触发告警
	DisplayStatementCn *string `json:"displayStatementCn,omitempty" xml:"displayStatementCn,omitempty"`
	// The Chinese condition description of the alert rule. The referenced param is rendered by the frontend as a user-fillable field.
	//
	// example:
	//
	// Trigger when CPU usage exceeds {param}
	DisplayStatementEn *string `json:"displayStatementEn,omitempty" xml:"displayStatementEn,omitempty"`
	// The data duration for the alert rule, in seconds.
	//
	// example:
	//
	// 365
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// The query statement template.
	ExprTemplate *ListAlertMetricsResponseBodyDataExprTemplate `json:"exprTemplate,omitempty" xml:"exprTemplate,omitempty" type:"Struct"`
	// The extended properties related to business scenarios:
	//
	// - previewPromContent: Used to generate preview charts. The PromQL for the preview chart can differ from the PromQL executed by the actual rule.
	//
	// - previewPromLabel: Used to generate label filter options in the preview chart.
	//
	// example:
	//
	// {"previewPromLabel":"[]","previewPromContent":"{\"previewPromQL\":\"100 - avg by(instance, ecs_instance_id, ecs_instance_name, ecs_vpc_id, ecs_zone_id, region_id) (rate(node_cpu_seconds_total{mode=\\\"idle\\\"}[2m])) 	- 100 \",\"unit\":\"%\",\"lines\":[]}"}
	ExtInfo map[string]*string `json:"extInfo,omitempty" xml:"extInfo,omitempty"`
	// The shared filter conditions for metrics under the group. Metrics automatically inherit these filter conditions without the need for redundant definitions at the metric level.
	Filters []*AlertRuleAlertMetricFilterDef `json:"filters,omitempty" xml:"filters,omitempty" type:"Repeated"`
	// The key of the group to which the metric belongs.
	//
	// example:
	//
	// ecs
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The shared parameters under the group, which are automatically inherited by all metrics. Only read-only text type parameters can be defined at the group level.
	//
	// - If a parameter value references other parameters, the referenced parameters must be defined first.
	Params []*AlertRuleAlertMetricParamDef `json:"params,omitempty" xml:"params,omitempty" type:"Repeated"`
	// The Chinese unit of the metric.
	//
	// example:
	//
	// %
	UnitCn *string `json:"unitCn,omitempty" xml:"unitCn,omitempty"`
	// The English unit of the metric.
	//
	// example:
	//
	// %
	UnitEn *string `json:"unitEn,omitempty" xml:"unitEn,omitempty"`
}

func (s ListAlertMetricsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAlertMetricsResponseBodyData) GetAlertLevel() *string {
	return s.AlertLevel
}

func (s *ListAlertMetricsResponseBodyData) GetAlertMessageCn() *string {
	return s.AlertMessageCn
}

func (s *ListAlertMetricsResponseBodyData) GetAlertMessageEn() *string {
	return s.AlertMessageEn
}

func (s *ListAlertMetricsResponseBodyData) GetAlertMetricId() *string {
	return s.AlertMetricId
}

func (s *ListAlertMetricsResponseBodyData) GetBaseUnit() *string {
	return s.BaseUnit
}

func (s *ListAlertMetricsResponseBodyData) GetDisplayNameCn() *string {
	return s.DisplayNameCn
}

func (s *ListAlertMetricsResponseBodyData) GetDisplayNameEn() *string {
	return s.DisplayNameEn
}

func (s *ListAlertMetricsResponseBodyData) GetDisplayStatementCn() *string {
	return s.DisplayStatementCn
}

func (s *ListAlertMetricsResponseBodyData) GetDisplayStatementEn() *string {
	return s.DisplayStatementEn
}

func (s *ListAlertMetricsResponseBodyData) GetDuration() *int64 {
	return s.Duration
}

func (s *ListAlertMetricsResponseBodyData) GetExprTemplate() *ListAlertMetricsResponseBodyDataExprTemplate {
	return s.ExprTemplate
}

func (s *ListAlertMetricsResponseBodyData) GetExtInfo() map[string]*string {
	return s.ExtInfo
}

func (s *ListAlertMetricsResponseBodyData) GetFilters() []*AlertRuleAlertMetricFilterDef {
	return s.Filters
}

func (s *ListAlertMetricsResponseBodyData) GetGroup() *string {
	return s.Group
}

func (s *ListAlertMetricsResponseBodyData) GetParams() []*AlertRuleAlertMetricParamDef {
	return s.Params
}

func (s *ListAlertMetricsResponseBodyData) GetUnitCn() *string {
	return s.UnitCn
}

func (s *ListAlertMetricsResponseBodyData) GetUnitEn() *string {
	return s.UnitEn
}

func (s *ListAlertMetricsResponseBodyData) SetAlertLevel(v string) *ListAlertMetricsResponseBodyData {
	s.AlertLevel = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetAlertMessageCn(v string) *ListAlertMetricsResponseBodyData {
	s.AlertMessageCn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetAlertMessageEn(v string) *ListAlertMetricsResponseBodyData {
	s.AlertMessageEn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetAlertMetricId(v string) *ListAlertMetricsResponseBodyData {
	s.AlertMetricId = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetBaseUnit(v string) *ListAlertMetricsResponseBodyData {
	s.BaseUnit = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetDisplayNameCn(v string) *ListAlertMetricsResponseBodyData {
	s.DisplayNameCn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetDisplayNameEn(v string) *ListAlertMetricsResponseBodyData {
	s.DisplayNameEn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetDisplayStatementCn(v string) *ListAlertMetricsResponseBodyData {
	s.DisplayStatementCn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetDisplayStatementEn(v string) *ListAlertMetricsResponseBodyData {
	s.DisplayStatementEn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetDuration(v int64) *ListAlertMetricsResponseBodyData {
	s.Duration = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetExprTemplate(v *ListAlertMetricsResponseBodyDataExprTemplate) *ListAlertMetricsResponseBodyData {
	s.ExprTemplate = v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetExtInfo(v map[string]*string) *ListAlertMetricsResponseBodyData {
	s.ExtInfo = v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetFilters(v []*AlertRuleAlertMetricFilterDef) *ListAlertMetricsResponseBodyData {
	s.Filters = v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetGroup(v string) *ListAlertMetricsResponseBodyData {
	s.Group = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetParams(v []*AlertRuleAlertMetricParamDef) *ListAlertMetricsResponseBodyData {
	s.Params = v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetUnitCn(v string) *ListAlertMetricsResponseBodyData {
	s.UnitCn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) SetUnitEn(v string) *ListAlertMetricsResponseBodyData {
	s.UnitEn = &v
	return s
}

func (s *ListAlertMetricsResponseBodyData) Validate() error {
	if s.ExprTemplate != nil {
		if err := s.ExprTemplate.Validate(); err != nil {
			return err
		}
	}
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Params != nil {
		for _, item := range s.Params {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAlertMetricsResponseBodyDataExprTemplate struct {
	// The PromQL template.
	//
	// example:
	//
	// sum(rate(container_cpu_usage_seconds_total[5m])) by (pod_name)
	Tpl *string `json:"tpl,omitempty" xml:"tpl,omitempty"`
	// The expression template type. Valid values: SIMPLE_EXPR_TPL and LOOP_JOIN_EXPR_TPL.
	//
	// example:
	//
	// SIMPLE_EXPR_TPL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListAlertMetricsResponseBodyDataExprTemplate) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricsResponseBodyDataExprTemplate) GoString() string {
	return s.String()
}

func (s *ListAlertMetricsResponseBodyDataExprTemplate) GetTpl() *string {
	return s.Tpl
}

func (s *ListAlertMetricsResponseBodyDataExprTemplate) GetType() *string {
	return s.Type
}

func (s *ListAlertMetricsResponseBodyDataExprTemplate) SetTpl(v string) *ListAlertMetricsResponseBodyDataExprTemplate {
	s.Tpl = &v
	return s
}

func (s *ListAlertMetricsResponseBodyDataExprTemplate) SetType(v string) *ListAlertMetricsResponseBodyDataExprTemplate {
	s.Type = &v
	return s
}

func (s *ListAlertMetricsResponseBodyDataExprTemplate) Validate() error {
	return dara.Validate(s)
}
