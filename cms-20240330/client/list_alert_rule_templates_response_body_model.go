// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAlertRuleTemplatesResponseBodyData) *ListAlertRuleTemplatesResponseBody
	GetData() []*ListAlertRuleTemplatesResponseBodyData
	SetMaxResults(v int32) *ListAlertRuleTemplatesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRuleTemplatesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAlertRuleTemplatesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAlertRuleTemplatesResponseBody
	GetTotalCount() *int32
}

type ListAlertRuleTemplatesResponseBody struct {
	// The list of alert rule templates.
	Data []*ListAlertRuleTemplatesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to query the next page. The string before the first hyphen is the page number of the next page. When you query the next page, use this page number as the value of the nextToken request parameter.
	//
	// example:
	//
	// 2-42d8-4f3c-8a17-5b2d4061f9ce
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 264C3E89-XXXX-XXXX-XXXX-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 417
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAlertRuleTemplatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplatesResponseBody) GetData() []*ListAlertRuleTemplatesResponseBodyData {
	return s.Data
}

func (s *ListAlertRuleTemplatesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRuleTemplatesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRuleTemplatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertRuleTemplatesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertRuleTemplatesResponseBody) SetData(v []*ListAlertRuleTemplatesResponseBodyData) *ListAlertRuleTemplatesResponseBody {
	s.Data = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBody) SetMaxResults(v int32) *ListAlertRuleTemplatesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBody) SetNextToken(v string) *ListAlertRuleTemplatesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBody) SetRequestId(v string) *ListAlertRuleTemplatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBody) SetTotalCount(v int32) *ListAlertRuleTemplatesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBody) Validate() error {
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

type ListAlertRuleTemplatesResponseBodyData struct {
	// The unique ID of the alert rule template.
	//
	// example:
	//
	// a1b2c3d4-e5f6-7890-1234-567890abcdef
	AlertRuleTemplateId *string `json:"alertRuleTemplateId,omitempty" xml:"alertRuleTemplateId,omitempty"`
	// The Chinese annotations in key-value pair format.
	//
	// example:
	//
	// {"_cms_rule_template_group":"ActionTrail"}
	AnnotationsCn map[string]*string `json:"annotationsCn,omitempty" xml:"annotationsCn,omitempty"`
	// The English annotations in key-value pair format.
	//
	// example:
	//
	// {"_cms_rule_template_group":"actiontrail"}
	AnnotationsEn map[string]*string `json:"annotationsEn,omitempty" xml:"annotationsEn,omitempty"`
	// The business source (monitoring type), which identifies the business source of the rule.
	//
	// example:
	//
	// log_audit
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// The condition configuration of the alert rule. The fields contained in this configuration object depend on the condition type specified by the type field. Different condition types apply to different fields.
	Condition *AlertRuleCondition `json:"condition,omitempty" xml:"condition,omitempty"`
	// The datasource config of the alert rule. The fields contained in this configuration object depend on the data source type specified by the type field. Different data source types apply to different fields.
	Datasource *AlertRuleDataSource `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// The Chinese description.
	//
	// example:
	//
	// An alert is triggered when the CPU usage exceeds 80%
	DescriptionCn *string `json:"descriptionCn,omitempty" xml:"descriptionCn,omitempty"`
	// The English description.
	//
	// example:
	//
	// Trigger alert when CPU usage exceeds 80%
	DescriptionEn *string `json:"descriptionEn,omitempty" xml:"descriptionEn,omitempty"`
	// The Chinese display name.
	//
	// example:
	//
	// 高CPU使用率告警
	DisplayNameCn *string `json:"displayNameCn,omitempty" xml:"displayNameCn,omitempty"`
	// The English display name.
	//
	// example:
	//
	// High CPU Usage Alert
	DisplayNameEn *string `json:"displayNameEn,omitempty" xml:"displayNameEn,omitempty"`
	// The alert check interval, in seconds.
	//
	// example:
	//
	// 60
	Interval *int64 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The labels of the alert rule, which can be used for a filtered query of active rules or alert events generated by the rule.
	//
	// example:
	//
	// {"_cms_log_audit_rule_type":"actiontrail","_cms_log_audit_rule_template_id":"console_login_fail","_cms_log_audit_rule_threat_type":"brute_force"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The alert level.
	//
	// example:
	//
	// INFO
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// The alert message in Chinese.
	//
	// example:
	//
	// 服务器 [i-xxxxxx] 的 CPU 使用率达到 85%
	MessageCn *string `json:"messageCn,omitempty" xml:"messageCn,omitempty"`
	// The alert message in English.
	//
	// example:
	//
	// Server [i-xxxxxx] CPU usage reached 85%
	MessageEn *string `json:"messageEn,omitempty" xml:"messageEn,omitempty"`
	// The query configuration of the alert rule. The fields contained in this configuration object depend on the query type specified by the type field. Different query types apply to different fields.
	Query *AlertRuleQuery `json:"query,omitempty" xml:"query,omitempty"`
}

func (s ListAlertRuleTemplatesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplatesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetAlertRuleTemplateId() *string {
	return s.AlertRuleTemplateId
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetAnnotationsCn() map[string]*string {
	return s.AnnotationsCn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetAnnotationsEn() map[string]*string {
	return s.AnnotationsEn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetBizSource() *string {
	return s.BizSource
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetCondition() *AlertRuleCondition {
	return s.Condition
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetDatasource() *AlertRuleDataSource {
	return s.Datasource
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetDescriptionCn() *string {
	return s.DescriptionCn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetDescriptionEn() *string {
	return s.DescriptionEn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetDisplayNameCn() *string {
	return s.DisplayNameCn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetDisplayNameEn() *string {
	return s.DisplayNameEn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetInterval() *int64 {
	return s.Interval
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetLevel() *string {
	return s.Level
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetMessageCn() *string {
	return s.MessageCn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetMessageEn() *string {
	return s.MessageEn
}

func (s *ListAlertRuleTemplatesResponseBodyData) GetQuery() *AlertRuleQuery {
	return s.Query
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetAlertRuleTemplateId(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.AlertRuleTemplateId = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetAnnotationsCn(v map[string]*string) *ListAlertRuleTemplatesResponseBodyData {
	s.AnnotationsCn = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetAnnotationsEn(v map[string]*string) *ListAlertRuleTemplatesResponseBodyData {
	s.AnnotationsEn = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetBizSource(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.BizSource = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetCondition(v *AlertRuleCondition) *ListAlertRuleTemplatesResponseBodyData {
	s.Condition = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetDatasource(v *AlertRuleDataSource) *ListAlertRuleTemplatesResponseBodyData {
	s.Datasource = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetDescriptionCn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.DescriptionCn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetDescriptionEn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.DescriptionEn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetDisplayNameCn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.DisplayNameCn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetDisplayNameEn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.DisplayNameEn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetInterval(v int64) *ListAlertRuleTemplatesResponseBodyData {
	s.Interval = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetLabels(v map[string]*string) *ListAlertRuleTemplatesResponseBodyData {
	s.Labels = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetLevel(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.Level = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetMessageCn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.MessageCn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetMessageEn(v string) *ListAlertRuleTemplatesResponseBodyData {
	s.MessageEn = &v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) SetQuery(v *AlertRuleQuery) *ListAlertRuleTemplatesResponseBodyData {
	s.Query = v
	return s
}

func (s *ListAlertRuleTemplatesResponseBodyData) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	if s.Datasource != nil {
		if err := s.Datasource.Validate(); err != nil {
			return err
		}
	}
	if s.Query != nil {
		if err := s.Query.Validate(); err != nil {
			return err
		}
	}
	return nil
}
