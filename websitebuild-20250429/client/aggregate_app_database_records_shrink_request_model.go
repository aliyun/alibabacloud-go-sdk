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
	// The business ID of the target site. Specify a site that the current account has permissions to manage and for which standard CMS is initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The name of the field used to query distinct values. This parameter applies only to the distinct_values mode.
	//
	// example:
	//
	// status
	DistinctField *string `json:"DistinctField,omitempty" xml:"DistinctField,omitempty"`
	// The list of filter conditions. Each condition specifies a field (Field), an operator (Op), and a comparison value (Value).
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The list of grouping fields. You can specify up to two fields. This parameter is used only in group_agg mode.
	GroupByShrink *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	// Specifies whether to include soft-deleted primary records. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeleted *bool `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	// The maximum number of rows to return in the aggregation results. Maximum value: 2000.
	//
	// example:
	//
	// 100
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The list of aggregation metrics. The Op parameter supports count, min, and max. The Field parameter specifies the field to be aggregated, and the Alias parameter specifies the name of the result column.
	MetricsShrink *string `json:"Metrics,omitempty" xml:"Metrics,omitempty"`
	// The statistical method. Valid values:
	//
	// - group_agg: Performs grouping and aggregation by field.
	//
	// - distinct_values: Queries values to deduplicate.
	//
	// - jsonb_specs_summary: Summarizes product specifications.
	//
	// example:
	//
	// group_agg
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products represents products.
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
