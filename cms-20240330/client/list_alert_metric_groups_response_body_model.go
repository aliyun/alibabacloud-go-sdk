// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAlertMetricGroupsResponseBodyData) *ListAlertMetricGroupsResponseBody
	GetData() []*ListAlertMetricGroupsResponseBodyData
	SetMaxResults(v int32) *ListAlertMetricGroupsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertMetricGroupsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAlertMetricGroupsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAlertMetricGroupsResponseBody
	GetTotalCount() *int32
}

type ListAlertMetricGroupsResponseBody struct {
	// The list of alert metric groups.
	Data []*ListAlertMetricGroupsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 104
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// 2-4b9f-4a24-9a70-3c1e5b7d2048
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 123123-3213-345-9941-345345345
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 66
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAlertMetricGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertMetricGroupsResponseBody) GetData() []*ListAlertMetricGroupsResponseBodyData {
	return s.Data
}

func (s *ListAlertMetricGroupsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertMetricGroupsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertMetricGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertMetricGroupsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertMetricGroupsResponseBody) SetData(v []*ListAlertMetricGroupsResponseBodyData) *ListAlertMetricGroupsResponseBody {
	s.Data = v
	return s
}

func (s *ListAlertMetricGroupsResponseBody) SetMaxResults(v int32) *ListAlertMetricGroupsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBody) SetNextToken(v string) *ListAlertMetricGroupsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBody) SetRequestId(v string) *ListAlertMetricGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBody) SetTotalCount(v int32) *ListAlertMetricGroupsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBody) Validate() error {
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

type ListAlertMetricGroupsResponseBodyData struct {
	// The unique ID of the alert metric group. You can use a period (.) as a separator to distinguish the hierarchical structure.
	//
	// example:
	//
	// group-ecs
	AlertMetricGroupId *string `json:"alertMetricGroupId,omitempty" xml:"alertMetricGroupId,omitempty"`
	// The list of supported data source types.
	//
	// example:
	//
	// ecs,rds,k8s
	DatasourceTypes *string `json:"datasourceTypes,omitempty" xml:"datasourceTypes,omitempty"`
	// The Chinese description.
	//
	// example:
	//
	// 用于ECS实例CPU、内存等核心指标监控
	DescriptionCn *string `json:"descriptionCn,omitempty" xml:"descriptionCn,omitempty"`
	// The English description.
	//
	// example:
	//
	// For monitoring CPU, memory and other core metrics of ECS instances
	DescriptionEn *string `json:"descriptionEn,omitempty" xml:"descriptionEn,omitempty"`
	// The Chinese display name.
	//
	// example:
	//
	// ECS instance monitoring
	DisplayNameCn *string `json:"displayNameCn,omitempty" xml:"displayNameCn,omitempty"`
	// The English display name.
	//
	// example:
	//
	// ECS Instance Monitoring
	DisplayNameEn *string `json:"displayNameEn,omitempty" xml:"displayNameEn,omitempty"`
	// The shared filters for metrics under the group. Metrics automatically inherit these filters without the need for redundant definitions at the metric level.
	Filters []*AlertRuleAlertMetricFilterDef `json:"filters,omitempty" xml:"filters,omitempty" type:"Repeated"`
	// The sort priority. A larger value indicates a higher priority among items at the same level.
	//
	// example:
	//
	// 10
	OrderIndex *int32 `json:"orderIndex,omitempty" xml:"orderIndex,omitempty"`
	// The shared parameters for the group, which are automatically inherited by all metrics. Only read-only text parameters can be defined at the group level. If a parameter value references other parameters, the referenced parameters must be defined first.
	Params []*AlertRuleAlertMetricParamDef `json:"params,omitempty" xml:"params,omitempty" type:"Repeated"`
}

func (s ListAlertMetricGroupsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricGroupsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAlertMetricGroupsResponseBodyData) GetAlertMetricGroupId() *string {
	return s.AlertMetricGroupId
}

func (s *ListAlertMetricGroupsResponseBodyData) GetDatasourceTypes() *string {
	return s.DatasourceTypes
}

func (s *ListAlertMetricGroupsResponseBodyData) GetDescriptionCn() *string {
	return s.DescriptionCn
}

func (s *ListAlertMetricGroupsResponseBodyData) GetDescriptionEn() *string {
	return s.DescriptionEn
}

func (s *ListAlertMetricGroupsResponseBodyData) GetDisplayNameCn() *string {
	return s.DisplayNameCn
}

func (s *ListAlertMetricGroupsResponseBodyData) GetDisplayNameEn() *string {
	return s.DisplayNameEn
}

func (s *ListAlertMetricGroupsResponseBodyData) GetFilters() []*AlertRuleAlertMetricFilterDef {
	return s.Filters
}

func (s *ListAlertMetricGroupsResponseBodyData) GetOrderIndex() *int32 {
	return s.OrderIndex
}

func (s *ListAlertMetricGroupsResponseBodyData) GetParams() []*AlertRuleAlertMetricParamDef {
	return s.Params
}

func (s *ListAlertMetricGroupsResponseBodyData) SetAlertMetricGroupId(v string) *ListAlertMetricGroupsResponseBodyData {
	s.AlertMetricGroupId = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetDatasourceTypes(v string) *ListAlertMetricGroupsResponseBodyData {
	s.DatasourceTypes = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetDescriptionCn(v string) *ListAlertMetricGroupsResponseBodyData {
	s.DescriptionCn = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetDescriptionEn(v string) *ListAlertMetricGroupsResponseBodyData {
	s.DescriptionEn = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetDisplayNameCn(v string) *ListAlertMetricGroupsResponseBodyData {
	s.DisplayNameCn = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetDisplayNameEn(v string) *ListAlertMetricGroupsResponseBodyData {
	s.DisplayNameEn = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetFilters(v []*AlertRuleAlertMetricFilterDef) *ListAlertMetricGroupsResponseBodyData {
	s.Filters = v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetOrderIndex(v int32) *ListAlertMetricGroupsResponseBodyData {
	s.OrderIndex = &v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) SetParams(v []*AlertRuleAlertMetricParamDef) *ListAlertMetricGroupsResponseBodyData {
	s.Params = v
	return s
}

func (s *ListAlertMetricGroupsResponseBodyData) Validate() error {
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
