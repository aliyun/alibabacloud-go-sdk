// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTicketsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBeginDate(v int64) *ListTicketsRequest
	GetBeginDate() *int64
	SetEndDate(v int64) *ListTicketsRequest
	GetEndDate() *int64
	SetKeyword(v string) *ListTicketsRequest
	GetKeyword() *string
	SetPageNumber(v int32) *ListTicketsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTicketsRequest
	GetPageSize() *int32
	SetStatusList(v []*string) *ListTicketsRequest
	GetStatusList() []*string
	SetTicketId(v string) *ListTicketsRequest
	GetTicketId() *string
}

type ListTicketsRequest struct {
	BeginDate *int64  `json:"BeginDate,omitempty" xml:"BeginDate,omitempty"`
	EndDate   *int64  `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	Keyword   *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// This parameter is required.
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// This parameter is required.
	PageSize   *int32    `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
	TicketId   *string   `json:"TicketId,omitempty" xml:"TicketId,omitempty"`
}

func (s ListTicketsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTicketsRequest) GoString() string {
	return s.String()
}

func (s *ListTicketsRequest) GetBeginDate() *int64 {
	return s.BeginDate
}

func (s *ListTicketsRequest) GetEndDate() *int64 {
	return s.EndDate
}

func (s *ListTicketsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListTicketsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTicketsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTicketsRequest) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListTicketsRequest) GetTicketId() *string {
	return s.TicketId
}

func (s *ListTicketsRequest) SetBeginDate(v int64) *ListTicketsRequest {
	s.BeginDate = &v
	return s
}

func (s *ListTicketsRequest) SetEndDate(v int64) *ListTicketsRequest {
	s.EndDate = &v
	return s
}

func (s *ListTicketsRequest) SetKeyword(v string) *ListTicketsRequest {
	s.Keyword = &v
	return s
}

func (s *ListTicketsRequest) SetPageNumber(v int32) *ListTicketsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTicketsRequest) SetPageSize(v int32) *ListTicketsRequest {
	s.PageSize = &v
	return s
}

func (s *ListTicketsRequest) SetStatusList(v []*string) *ListTicketsRequest {
	s.StatusList = v
	return s
}

func (s *ListTicketsRequest) SetTicketId(v string) *ListTicketsRequest {
	s.TicketId = &v
	return s
}

func (s *ListTicketsRequest) Validate() error {
	return dara.Validate(s)
}
