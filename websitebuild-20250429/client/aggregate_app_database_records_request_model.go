// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAppDatabaseRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *AggregateAppDatabaseRecordsRequest
	GetBizId() *string
	SetDistinctField(v string) *AggregateAppDatabaseRecordsRequest
	GetDistinctField() *string
	SetFilters(v []map[string]interface{}) *AggregateAppDatabaseRecordsRequest
	GetFilters() []map[string]interface{}
	SetGroupBy(v []*string) *AggregateAppDatabaseRecordsRequest
	GetGroupBy() []*string
	SetIncludeDeleted(v bool) *AggregateAppDatabaseRecordsRequest
	GetIncludeDeleted() *bool
	SetLimit(v int32) *AggregateAppDatabaseRecordsRequest
	GetLimit() *int32
	SetMetrics(v []map[string]interface{}) *AggregateAppDatabaseRecordsRequest
	GetMetrics() []map[string]interface{}
	SetMode(v string) *AggregateAppDatabaseRecordsRequest
	GetMode() *string
	SetTable(v string) *AggregateAppDatabaseRecordsRequest
	GetTable() *string
}

type AggregateAppDatabaseRecordsRequest struct {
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
	Filters []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The list of grouping fields. You can specify up to two fields. This parameter is used only in group_agg mode.
	GroupBy []*string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty" type:"Repeated"`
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
	Metrics []map[string]interface{} `json:"Metrics,omitempty" xml:"Metrics,omitempty" type:"Repeated"`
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

func (s AggregateAppDatabaseRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsRequest) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsRequest) GetBizId() *string {
	return s.BizId
}

func (s *AggregateAppDatabaseRecordsRequest) GetDistinctField() *string {
	return s.DistinctField
}

func (s *AggregateAppDatabaseRecordsRequest) GetFilters() []map[string]interface{} {
	return s.Filters
}

func (s *AggregateAppDatabaseRecordsRequest) GetGroupBy() []*string {
	return s.GroupBy
}

func (s *AggregateAppDatabaseRecordsRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *AggregateAppDatabaseRecordsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *AggregateAppDatabaseRecordsRequest) GetMetrics() []map[string]interface{} {
	return s.Metrics
}

func (s *AggregateAppDatabaseRecordsRequest) GetMode() *string {
	return s.Mode
}

func (s *AggregateAppDatabaseRecordsRequest) GetTable() *string {
	return s.Table
}

func (s *AggregateAppDatabaseRecordsRequest) SetBizId(v string) *AggregateAppDatabaseRecordsRequest {
	s.BizId = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetDistinctField(v string) *AggregateAppDatabaseRecordsRequest {
	s.DistinctField = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetFilters(v []map[string]interface{}) *AggregateAppDatabaseRecordsRequest {
	s.Filters = v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetGroupBy(v []*string) *AggregateAppDatabaseRecordsRequest {
	s.GroupBy = v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetIncludeDeleted(v bool) *AggregateAppDatabaseRecordsRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetLimit(v int32) *AggregateAppDatabaseRecordsRequest {
	s.Limit = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetMetrics(v []map[string]interface{}) *AggregateAppDatabaseRecordsRequest {
	s.Metrics = v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetMode(v string) *AggregateAppDatabaseRecordsRequest {
	s.Mode = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) SetTable(v string) *AggregateAppDatabaseRecordsRequest {
	s.Table = &v
	return s
}

func (s *AggregateAppDatabaseRecordsRequest) Validate() error {
	return dara.Validate(s)
}
