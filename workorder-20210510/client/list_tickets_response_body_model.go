// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTicketsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListTicketsResponseBody
	GetCode() *int32
	SetData(v []*ListTicketsResponseBodyData) *ListTicketsResponseBody
	GetData() []*ListTicketsResponseBodyData
	SetMessage(v string) *ListTicketsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *ListTicketsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTicketsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListTicketsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListTicketsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListTicketsResponseBody
	GetTotalCount() *int64
}

type ListTicketsResponseBody struct {
	Code       *int32                         `json:"Code,omitempty" xml:"Code,omitempty"`
	Data       []*ListTicketsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message    *string                        `json:"Message,omitempty" xml:"Message,omitempty"`
	PageNumber *int32                         `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	PageSize   *int32                         `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	RequestId  *string                        `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success    *bool                          `json:"Success,omitempty" xml:"Success,omitempty"`
	TotalCount *int64                         `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListTicketsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTicketsResponseBody) GoString() string {
	return s.String()
}

func (s *ListTicketsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListTicketsResponseBody) GetData() []*ListTicketsResponseBodyData {
	return s.Data
}

func (s *ListTicketsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListTicketsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTicketsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTicketsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTicketsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListTicketsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListTicketsResponseBody) SetCode(v int32) *ListTicketsResponseBody {
	s.Code = &v
	return s
}

func (s *ListTicketsResponseBody) SetData(v []*ListTicketsResponseBodyData) *ListTicketsResponseBody {
	s.Data = v
	return s
}

func (s *ListTicketsResponseBody) SetMessage(v string) *ListTicketsResponseBody {
	s.Message = &v
	return s
}

func (s *ListTicketsResponseBody) SetPageNumber(v int32) *ListTicketsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListTicketsResponseBody) SetPageSize(v int32) *ListTicketsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListTicketsResponseBody) SetRequestId(v string) *ListTicketsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTicketsResponseBody) SetSuccess(v bool) *ListTicketsResponseBody {
	s.Success = &v
	return s
}

func (s *ListTicketsResponseBody) SetTotalCount(v int64) *ListTicketsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListTicketsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTicketsResponseBodyData struct {
	Status   *ListTicketsResponseBodyDataStatus `json:"Status,omitempty" xml:"Status,omitempty" type:"Struct"`
	TicketId *string                            `json:"TicketId,omitempty" xml:"TicketId,omitempty"`
	Title    *string                            `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s ListTicketsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTicketsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTicketsResponseBodyData) GetStatus() *ListTicketsResponseBodyDataStatus {
	return s.Status
}

func (s *ListTicketsResponseBodyData) GetTicketId() *string {
	return s.TicketId
}

func (s *ListTicketsResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *ListTicketsResponseBodyData) SetStatus(v *ListTicketsResponseBodyDataStatus) *ListTicketsResponseBodyData {
	s.Status = v
	return s
}

func (s *ListTicketsResponseBodyData) SetTicketId(v string) *ListTicketsResponseBodyData {
	s.TicketId = &v
	return s
}

func (s *ListTicketsResponseBodyData) SetTitle(v string) *ListTicketsResponseBodyData {
	s.Title = &v
	return s
}

func (s *ListTicketsResponseBodyData) Validate() error {
	if s.Status != nil {
		if err := s.Status.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTicketsResponseBodyDataStatus struct {
	Label *string `json:"Label,omitempty" xml:"Label,omitempty"`
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListTicketsResponseBodyDataStatus) String() string {
	return dara.Prettify(s)
}

func (s ListTicketsResponseBodyDataStatus) GoString() string {
	return s.String()
}

func (s *ListTicketsResponseBodyDataStatus) GetLabel() *string {
	return s.Label
}

func (s *ListTicketsResponseBodyDataStatus) GetValue() *string {
	return s.Value
}

func (s *ListTicketsResponseBodyDataStatus) SetLabel(v string) *ListTicketsResponseBodyDataStatus {
	s.Label = &v
	return s
}

func (s *ListTicketsResponseBodyDataStatus) SetValue(v string) *ListTicketsResponseBodyDataStatus {
	s.Value = &v
	return s
}

func (s *ListTicketsResponseBodyDataStatus) Validate() error {
	return dara.Validate(s)
}
