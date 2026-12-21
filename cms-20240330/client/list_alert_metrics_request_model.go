// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertMetricId(v string) *ListAlertMetricsRequest
	GetAlertMetricId() *string
	SetGroup(v string) *ListAlertMetricsRequest
	GetGroup() *string
	SetIncludeDetails(v bool) *ListAlertMetricsRequest
	GetIncludeDetails() *bool
	SetLang(v string) *ListAlertMetricsRequest
	GetLang() *string
	SetMaxResults(v int32) *ListAlertMetricsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertMetricsRequest
	GetNextToken() *string
}

type ListAlertMetricsRequest struct {
	// The unique ID of the metric.
	//
	// example:
	//
	// cpu.usage
	AlertMetricId *string `json:"alertMetricId,omitempty" xml:"alertMetricId,omitempty"`
	// The metric group ID used to filter metrics within the group.
	//
	// example:
	//
	// web-service-group
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// Specifies whether to include detail fields such as exprTemplate, params, and filters.
	//
	// example:
	//
	// true
	IncludeDetails *bool `json:"includeDetails,omitempty" xml:"includeDetails,omitempty"`
	// Specifies the language for the alert metric text. If you pass `en` (case-insensitive), the English metric data is used. If you omit this parameter or pass other values, the default metric data is used.
	//
	// example:
	//
	// en
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 1004
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The page number to query, passed as a string. The starting page and default page are both page 1.
	//
	// example:
	//
	// 2
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAlertMetricsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricsRequest) GoString() string {
	return s.String()
}

func (s *ListAlertMetricsRequest) GetAlertMetricId() *string {
	return s.AlertMetricId
}

func (s *ListAlertMetricsRequest) GetGroup() *string {
	return s.Group
}

func (s *ListAlertMetricsRequest) GetIncludeDetails() *bool {
	return s.IncludeDetails
}

func (s *ListAlertMetricsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAlertMetricsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertMetricsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertMetricsRequest) SetAlertMetricId(v string) *ListAlertMetricsRequest {
	s.AlertMetricId = &v
	return s
}

func (s *ListAlertMetricsRequest) SetGroup(v string) *ListAlertMetricsRequest {
	s.Group = &v
	return s
}

func (s *ListAlertMetricsRequest) SetIncludeDetails(v bool) *ListAlertMetricsRequest {
	s.IncludeDetails = &v
	return s
}

func (s *ListAlertMetricsRequest) SetLang(v string) *ListAlertMetricsRequest {
	s.Lang = &v
	return s
}

func (s *ListAlertMetricsRequest) SetMaxResults(v int32) *ListAlertMetricsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertMetricsRequest) SetNextToken(v string) *ListAlertMetricsRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertMetricsRequest) Validate() error {
	return dara.Validate(s)
}
