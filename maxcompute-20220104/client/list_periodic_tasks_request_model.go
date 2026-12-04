// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListPeriodicTasksRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListPeriodicTasksRequest
	GetMaxItem() *int32
	SetOrder(v bool) *ListPeriodicTasksRequest
	GetOrder() *bool
	SetSchema(v string) *ListPeriodicTasksRequest
	GetSchema() *string
	SetSortField(v string) *ListPeriodicTasksRequest
	GetSortField() *string
	SetStatus(v string) *ListPeriodicTasksRequest
	GetStatus() *string
	SetTaskNamePrefix(v string) *ListPeriodicTasksRequest
	GetTaskNamePrefix() *string
}

type ListPeriodicTasksRequest struct {
	Marker         *string `json:"marker,omitempty" xml:"marker,omitempty"`
	MaxItem        *int32  `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	Order          *bool   `json:"order,omitempty" xml:"order,omitempty"`
	Schema         *string `json:"schema,omitempty" xml:"schema,omitempty"`
	SortField      *string `json:"sortField,omitempty" xml:"sortField,omitempty"`
	Status         *string `json:"status,omitempty" xml:"status,omitempty"`
	TaskNamePrefix *string `json:"taskNamePrefix,omitempty" xml:"taskNamePrefix,omitempty"`
}

func (s ListPeriodicTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTasksRequest) GoString() string {
	return s.String()
}

func (s *ListPeriodicTasksRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListPeriodicTasksRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListPeriodicTasksRequest) GetOrder() *bool {
	return s.Order
}

func (s *ListPeriodicTasksRequest) GetSchema() *string {
	return s.Schema
}

func (s *ListPeriodicTasksRequest) GetSortField() *string {
	return s.SortField
}

func (s *ListPeriodicTasksRequest) GetStatus() *string {
	return s.Status
}

func (s *ListPeriodicTasksRequest) GetTaskNamePrefix() *string {
	return s.TaskNamePrefix
}

func (s *ListPeriodicTasksRequest) SetMarker(v string) *ListPeriodicTasksRequest {
	s.Marker = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetMaxItem(v int32) *ListPeriodicTasksRequest {
	s.MaxItem = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetOrder(v bool) *ListPeriodicTasksRequest {
	s.Order = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetSchema(v string) *ListPeriodicTasksRequest {
	s.Schema = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetSortField(v string) *ListPeriodicTasksRequest {
	s.SortField = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetStatus(v string) *ListPeriodicTasksRequest {
	s.Status = &v
	return s
}

func (s *ListPeriodicTasksRequest) SetTaskNamePrefix(v string) *ListPeriodicTasksRequest {
	s.TaskNamePrefix = &v
	return s
}

func (s *ListPeriodicTasksRequest) Validate() error {
	return dara.Validate(s)
}
