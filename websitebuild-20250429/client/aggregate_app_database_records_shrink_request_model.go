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
	BizId          *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	DistinctField  *string `json:"DistinctField,omitempty" xml:"DistinctField,omitempty"`
	FiltersShrink  *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	GroupByShrink  *string `json:"GroupBy,omitempty" xml:"GroupBy,omitempty"`
	IncludeDeleted *bool   `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	Limit          *int32  `json:"Limit,omitempty" xml:"Limit,omitempty"`
	MetricsShrink  *string `json:"Metrics,omitempty" xml:"Metrics,omitempty"`
	Mode           *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	Table          *string `json:"Table,omitempty" xml:"Table,omitempty"`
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
