// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAlertRulesResponseBodyData) *ListAlertRulesResponseBody
	GetData() []*ListAlertRulesResponseBodyData
	SetMaxResults(v int32) *ListAlertRulesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRulesResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListAlertRulesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertRulesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListAlertRulesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAlertRulesResponseBody
	GetTotalCount() *int32
}

type ListAlertRulesResponseBody struct {
	Data []*ListAlertRulesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// example:
	//
	// 2-ba4d-4b9f-aa24-dcb067a30f1c
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A7488E71-8287-5C58-8CB6-7C6758750D9A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// example:
	//
	// 81
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAlertRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBody) GetData() []*ListAlertRulesResponseBodyData {
	return s.Data
}

func (s *ListAlertRulesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRulesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertRulesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertRulesResponseBody) SetData(v []*ListAlertRulesResponseBodyData) *ListAlertRulesResponseBody {
	s.Data = v
	return s
}

func (s *ListAlertRulesResponseBody) SetMaxResults(v int32) *ListAlertRulesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRulesResponseBody) SetNextToken(v string) *ListAlertRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertRulesResponseBody) SetPageNumber(v int32) *ListAlertRulesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRulesResponseBody) SetPageSize(v int32) *ListAlertRulesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAlertRulesResponseBody) SetRequestId(v string) *ListAlertRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertRulesResponseBody) SetTotalCount(v int32) *ListAlertRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAlertRulesResponseBody) Validate() error {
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

type ListAlertRulesResponseBodyData struct {
	// example:
	//
	// b3af7daa-7545-4975-a077-81d7f65f299f
	AlertRuleId *string            `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	Annotations map[string]*string `json:"annotations,omitempty" xml:"annotations,omitempty"`
	// example:
	//
	// log_audit
	BizSource *string             `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	Condition *AlertRuleCondition `json:"condition,omitempty" xml:"condition,omitempty"`
	// example:
	//
	// integrationCenter
	CreatedBy  *string              `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	Datasource *AlertRuleDataSource `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// example:
	//
	// CMS_BASIC_DS
	DatasourceType *string `json:"datasourceType,omitempty" xml:"datasourceType,omitempty"`
	// example:
	//
	// 集群Pod出现CrashLooping异常
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// example:
	//
	// 1751608363000
	GmtCreate *int64 `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// example:
	//
	// 1751608363000
	GmtModified *int64 `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// example:
	//
	// 60
	Interval *int64             `json:"interval,omitempty" xml:"interval,omitempty"`
	Labels   map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// example:
	//
	// INFO
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// example:
	//
	// 运行在实例{{$tags.instanceId}}上的进程{{$tags.comm}}【用户名：{{$tags.user}}，pid：{{$tags.pid}}】的僵尸子进程数量大于 128，当前值{{ printf "%.0f" $value }}
	Message                    *string `json:"message,omitempty" xml:"message,omitempty"`
	ObserveResourceGlobalScope *bool   `json:"observeResourceGlobalScope,omitempty" xml:"observeResourceGlobalScope,omitempty"`
	// example:
	//
	// app-1,app-2
	ObserveResourceList *string `json:"observeResourceList,omitempty" xml:"observeResourceList,omitempty"`
	// example:
	//
	// apm.service
	ObserveResourceType *string         `json:"observeResourceType,omitempty" xml:"observeResourceType,omitempty"`
	Query               *AlertRuleQuery `json:"query,omitempty" xml:"query,omitempty"`
	// example:
	//
	// cn-hangzhou
	RegionId *string        `json:"regionId,omitempty" xml:"regionId,omitempty"`
	Send     *AlertRuleSend `json:"send,omitempty" xml:"send,omitempty"`
	// example:
	//
	// 3
	SeverityFlags *int32 `json:"severityFlags,omitempty" xml:"severityFlags,omitempty"`
	// example:
	//
	// Ok
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// default-cms-<userId>-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListAlertRulesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRulesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAlertRulesResponseBodyData) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *ListAlertRulesResponseBodyData) GetAnnotations() map[string]*string {
	return s.Annotations
}

func (s *ListAlertRulesResponseBodyData) GetBizSource() *string {
	return s.BizSource
}

func (s *ListAlertRulesResponseBodyData) GetCondition() *AlertRuleCondition {
	return s.Condition
}

func (s *ListAlertRulesResponseBodyData) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *ListAlertRulesResponseBodyData) GetDatasource() *AlertRuleDataSource {
	return s.Datasource
}

func (s *ListAlertRulesResponseBodyData) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *ListAlertRulesResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListAlertRulesResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListAlertRulesResponseBodyData) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *ListAlertRulesResponseBodyData) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListAlertRulesResponseBodyData) GetInterval() *int64 {
	return s.Interval
}

func (s *ListAlertRulesResponseBodyData) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListAlertRulesResponseBodyData) GetLevel() *string {
	return s.Level
}

func (s *ListAlertRulesResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *ListAlertRulesResponseBodyData) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *ListAlertRulesResponseBodyData) GetObserveResourceList() *string {
	return s.ObserveResourceList
}

func (s *ListAlertRulesResponseBodyData) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *ListAlertRulesResponseBodyData) GetQuery() *AlertRuleQuery {
	return s.Query
}

func (s *ListAlertRulesResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *ListAlertRulesResponseBodyData) GetSend() *AlertRuleSend {
	return s.Send
}

func (s *ListAlertRulesResponseBodyData) GetSeverityFlags() *int32 {
	return s.SeverityFlags
}

func (s *ListAlertRulesResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ListAlertRulesResponseBodyData) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListAlertRulesResponseBodyData) SetAlertRuleId(v string) *ListAlertRulesResponseBodyData {
	s.AlertRuleId = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetAnnotations(v map[string]*string) *ListAlertRulesResponseBodyData {
	s.Annotations = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetBizSource(v string) *ListAlertRulesResponseBodyData {
	s.BizSource = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetCondition(v *AlertRuleCondition) *ListAlertRulesResponseBodyData {
	s.Condition = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetCreatedBy(v string) *ListAlertRulesResponseBodyData {
	s.CreatedBy = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetDatasource(v *AlertRuleDataSource) *ListAlertRulesResponseBodyData {
	s.Datasource = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetDatasourceType(v string) *ListAlertRulesResponseBodyData {
	s.DatasourceType = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetDisplayName(v string) *ListAlertRulesResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetEnabled(v bool) *ListAlertRulesResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetGmtCreate(v int64) *ListAlertRulesResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetGmtModified(v int64) *ListAlertRulesResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetInterval(v int64) *ListAlertRulesResponseBodyData {
	s.Interval = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetLabels(v map[string]*string) *ListAlertRulesResponseBodyData {
	s.Labels = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetLevel(v string) *ListAlertRulesResponseBodyData {
	s.Level = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetMessage(v string) *ListAlertRulesResponseBodyData {
	s.Message = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetObserveResourceGlobalScope(v bool) *ListAlertRulesResponseBodyData {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetObserveResourceList(v string) *ListAlertRulesResponseBodyData {
	s.ObserveResourceList = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetObserveResourceType(v string) *ListAlertRulesResponseBodyData {
	s.ObserveResourceType = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetQuery(v *AlertRuleQuery) *ListAlertRulesResponseBodyData {
	s.Query = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetRegionId(v string) *ListAlertRulesResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetSend(v *AlertRuleSend) *ListAlertRulesResponseBodyData {
	s.Send = v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetSeverityFlags(v int32) *ListAlertRulesResponseBodyData {
	s.SeverityFlags = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetStatus(v string) *ListAlertRulesResponseBodyData {
	s.Status = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) SetWorkspace(v string) *ListAlertRulesResponseBodyData {
	s.Workspace = &v
	return s
}

func (s *ListAlertRulesResponseBodyData) Validate() error {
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
	if s.Send != nil {
		if err := s.Send.Validate(); err != nil {
			return err
		}
	}
	return nil
}
