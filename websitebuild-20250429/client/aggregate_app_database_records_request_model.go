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
	Filters []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The array of grouping fields.
	GroupBy []*string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty" type:"Repeated"`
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
	Metrics []map[string]interface{} `json:"Metrics,omitempty" xml:"Metrics,omitempty" type:"Repeated"`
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
