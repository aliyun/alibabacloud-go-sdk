// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTaskJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *ListPeriodicTaskJobsRequest
	GetEndTime() *int64
	SetMarker(v string) *ListPeriodicTaskJobsRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListPeriodicTaskJobsRequest
	GetMaxItem() *int32
	SetOrder(v bool) *ListPeriodicTaskJobsRequest
	GetOrder() *bool
	SetSchema(v string) *ListPeriodicTaskJobsRequest
	GetSchema() *string
	SetSortField(v string) *ListPeriodicTaskJobsRequest
	GetSortField() *string
	SetStartTime(v int64) *ListPeriodicTaskJobsRequest
	GetStartTime() *int64
	SetStatus(v string) *ListPeriodicTaskJobsRequest
	GetStatus() *string
}

type ListPeriodicTaskJobsRequest struct {
	// This parameter is required.
	EndTime   *int64  `json:"endTime,omitempty" xml:"endTime,omitempty"`
	Marker    *string `json:"marker,omitempty" xml:"marker,omitempty"`
	MaxItem   *int32  `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	Order     *bool   `json:"order,omitempty" xml:"order,omitempty"`
	Schema    *string `json:"schema,omitempty" xml:"schema,omitempty"`
	SortField *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	// This parameter is required.
	StartTime *int64  `json:"startTime,omitempty" xml:"startTime,omitempty"`
	Status    *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListPeriodicTaskJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTaskJobsRequest) GoString() string {
	return s.String()
}

func (s *ListPeriodicTaskJobsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListPeriodicTaskJobsRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListPeriodicTaskJobsRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListPeriodicTaskJobsRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListPeriodicTaskJobsRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListPeriodicTaskJobsRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListPeriodicTaskJobsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListPeriodicTaskJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListPeriodicTaskJobsRequest) SetEndTime(v int64) *ListPeriodicTaskJobsRequest {
	s.EndTime = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetMarker(v string) *ListPeriodicTaskJobsRequest {
	s.Marker = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetMaxItem(v int32) *ListPeriodicTaskJobsRequest {
	s.MaxItem = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetOrder(v bool) *ListPeriodicTaskJobsRequest {
	s.Order = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetSchema(v string) *ListPeriodicTaskJobsRequest {
	s.Schema = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetSortField(v string) *ListPeriodicTaskJobsRequest {
	s.SortField = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetStartTime(v int64) *ListPeriodicTaskJobsRequest {
	s.StartTime = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) SetStatus(v string) *ListPeriodicTaskJobsRequest {
	s.Status = &v
	return s
}

func (s *ListPeriodicTaskJobsRequest) Validate() error {
	return dara.Validate(s)
}
