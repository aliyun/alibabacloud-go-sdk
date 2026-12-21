// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertMetricGroupId(v string) *ListAlertMetricGroupsRequest
	GetAlertMetricGroupId() *string
	SetAlertMetricGroupIdPrefix(v string) *ListAlertMetricGroupsRequest
	GetAlertMetricGroupIdPrefix() *string
	SetDatasourceType(v string) *ListAlertMetricGroupsRequest
	GetDatasourceType() *string
	SetIncludeDetails(v bool) *ListAlertMetricGroupsRequest
	GetIncludeDetails() *bool
	SetLang(v string) *ListAlertMetricGroupsRequest
	GetLang() *string
	SetMaxResults(v int32) *ListAlertMetricGroupsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertMetricGroupsRequest
	GetNextToken() *string
}

type ListAlertMetricGroupsRequest struct {
	// The ID of the alert metric group.
	//
	// example:
	//
	// group-ecs
	AlertMetricGroupId *string `json:"alertMetricGroupId,omitempty" xml:"alertMetricGroupId,omitempty"`
	// Filters the results by the prefix of the alert metric group ID. If a non-empty value is specified, only groups whose IDs start with this value are returned.
	//
	// example:
	//
	// group-
	AlertMetricGroupIdPrefix *string `json:"alertMetricGroupIdPrefix,omitempty" xml:"alertMetricGroupIdPrefix,omitempty"`
	// The data source type used to filter alert metric groups that support a specific data source type.
	//
	// example:
	//
	// ecs
	DatasourceType *string `json:"datasourceType,omitempty" xml:"datasourceType,omitempty"`
	// Specifies whether to include configuration details such as params and filters.
	//
	// example:
	//
	// true
	IncludeDetails *bool `json:"includeDetails,omitempty" xml:"includeDetails,omitempty"`
	// Specifies the display language for the alert metric group content. If you specify `en`, the English version of the group content is queried. The value `en` is case-insensitive.
	//
	// example:
	//
	// en
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 300
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// aa9d0e569b880xxx
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAlertMetricGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricGroupsRequest) GoString() string {
	return s.String()
}

func (s *ListAlertMetricGroupsRequest) GetAlertMetricGroupId() *string {
	return s.AlertMetricGroupId
}

func (s *ListAlertMetricGroupsRequest) GetAlertMetricGroupIdPrefix() *string {
	return s.AlertMetricGroupIdPrefix
}

func (s *ListAlertMetricGroupsRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *ListAlertMetricGroupsRequest) GetIncludeDetails() *bool {
	return s.IncludeDetails
}

func (s *ListAlertMetricGroupsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAlertMetricGroupsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertMetricGroupsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertMetricGroupsRequest) SetAlertMetricGroupId(v string) *ListAlertMetricGroupsRequest {
	s.AlertMetricGroupId = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetAlertMetricGroupIdPrefix(v string) *ListAlertMetricGroupsRequest {
	s.AlertMetricGroupIdPrefix = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetDatasourceType(v string) *ListAlertMetricGroupsRequest {
	s.DatasourceType = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetIncludeDetails(v bool) *ListAlertMetricGroupsRequest {
	s.IncludeDetails = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetLang(v string) *ListAlertMetricGroupsRequest {
	s.Lang = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetMaxResults(v int32) *ListAlertMetricGroupsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) SetNextToken(v string) *ListAlertMetricGroupsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertMetricGroupsRequest) Validate() error {
	return dara.Validate(s)
}
