// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAppDatabaseRecordsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetBizId() *string
	SetDistinctField(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetDistinctField() *string
	SetFiltersShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetFiltersShrink() *string
	SetGroupByShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetGroupByShrink() *string
	SetIncludeDeleted(v bool) *AggregateAppDatabaseRecordsShrinkRequest
	GetIncludeDeleted() *bool
	SetLimit(v int32) *AggregateAppDatabaseRecordsShrinkRequest
	GetLimit() *int32
	SetMetricsShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetMetricsShrink() *string
	SetMode(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetMode() *string
	SetTable(v string) *AggregateAppDatabaseRecordsShrinkRequest
	GetTable() *string
}

type AggregateAppDatabaseRecordsShrinkRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and that has been initialized with the standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The name of the field used to query distinct values. This parameter is only applicable to the distinct_values mode.
	//
	// example:
	//
	// status
	DistinctField *string `json:"DistinctField,omitempty" xml:"DistinctField,omitempty"`
	// The filter conditions in JSON format.
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The array of grouping fields.
	GroupByShrink *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// Specifies whether to include soft-deleted primary records. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeleted *bool `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	// The maximum number of rows to return for the statistical results. Maximum value: 2000.
	//
	// example:
	//
	// 100
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The array of aggregation metrics.
	MetricsShrink *string `json:"Metrics,omitempty" xml:"Metrics,omitempty"`
	// The statistical method. group_agg performs grouping and aggregation by field, distinct_values queries deduplicate values, and jsonb_specs_summary summarizes item specifications.
	//
	// example:
	//
	// group_agg
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The name of the site content table. Use lowercase table names. The available options depend on the operation. For example, products represents items.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s AggregateAppDatabaseRecordsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsShrinkRequest) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetDistinctField() *string {
	return s.DistinctField
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetFiltersShrink() *string {
	return s.FiltersShrink
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetGroupByShrink() *string {
	return s.GroupByShrink
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetMetricsShrink() *string {
	return s.MetricsShrink
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetMode() *string {
	return s.Mode
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetBizId(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.BizId = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetDistinctField(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.DistinctField = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetFiltersShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.FiltersShrink = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetGroupByShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.GroupByShrink = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetIncludeDeleted(v bool) *AggregateAppDatabaseRecordsShrinkRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetLimit(v int32) *AggregateAppDatabaseRecordsShrinkRequest {
	s.Limit = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetMetricsShrink(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.MetricsShrink = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetMode(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.Mode = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) SetTable(v string) *AggregateAppDatabaseRecordsShrinkRequest {
	s.Table = &v
	return s
}

func (s *AggregateAppDatabaseRecordsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
