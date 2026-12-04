// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSimilarJobInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *ListSimilarJobInfosRequest
	GetAscOrder() *bool
	SetFrom(v int64) *ListSimilarJobInfosRequest
	GetFrom() *int64
	SetId(v string) *ListSimilarJobInfosRequest
	GetId() *string
	SetInstanceId(v string) *ListSimilarJobInfosRequest
	GetInstanceId() *string
	SetOrderColumn(v string) *ListSimilarJobInfosRequest
	GetOrderColumn() *string
	SetPageNumber(v int64) *ListSimilarJobInfosRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListSimilarJobInfosRequest
	GetPageSize() *int64
	SetTo(v int64) *ListSimilarJobInfosRequest
	GetTo() *int64
	SetType(v string) *ListSimilarJobInfosRequest
	GetType() *string
}

type ListSimilarJobInfosRequest struct {
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// This parameter is required.
	From        *int64  `json:"from,omitempty" xml:"from,omitempty"`
	Id          *string `json:"id,omitempty" xml:"id,omitempty"`
	InstanceId  *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	PageNumber  *int64  `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	PageSize    *int64  `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// This parameter is required.
	To   *int64  `json:"to,omitempty" xml:"to,omitempty"`
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListSimilarJobInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSimilarJobInfosRequest) GoString() string {
	return s.String()
}

func (s *ListSimilarJobInfosRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *ListSimilarJobInfosRequest) GetFrom() *int64 {
	return s.From
}

func (s *ListSimilarJobInfosRequest) GetId() *string {
	return s.Id
}

func (s *ListSimilarJobInfosRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListSimilarJobInfosRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *ListSimilarJobInfosRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListSimilarJobInfosRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListSimilarJobInfosRequest) GetTo() *int64 {
	return s.To
}

func (s *ListSimilarJobInfosRequest) GetType() *string {
	return s.Type
}

func (s *ListSimilarJobInfosRequest) SetAscOrder(v bool) *ListSimilarJobInfosRequest {
	s.AscOrder = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetFrom(v int64) *ListSimilarJobInfosRequest {
	s.From = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetId(v string) *ListSimilarJobInfosRequest {
	s.Id = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetInstanceId(v string) *ListSimilarJobInfosRequest {
	s.InstanceId = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetOrderColumn(v string) *ListSimilarJobInfosRequest {
	s.OrderColumn = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetPageNumber(v int64) *ListSimilarJobInfosRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetPageSize(v int64) *ListSimilarJobInfosRequest {
	s.PageSize = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetTo(v int64) *ListSimilarJobInfosRequest {
	s.To = &v
	return s
}

func (s *ListSimilarJobInfosRequest) SetType(v string) *ListSimilarJobInfosRequest {
	s.Type = &v
	return s
}

func (s *ListSimilarJobInfosRequest) Validate() error {
	return dara.Validate(s)
}
