// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueCheckResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaIssueCheckResponseBodyData) *TravelokaIssueCheckResponseBody
	GetData() *TravelokaIssueCheckResponseBodyData
	SetErrorCode(v string) *TravelokaIssueCheckResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaIssueCheckResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaIssueCheckResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaIssueCheckResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaIssueCheckResponseBody
	GetTracerId() *string
}

type TravelokaIssueCheckResponseBody struct {
	Data *TravelokaIssueCheckResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// CreateOrderFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 创建订单失败
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// example:
	//
	// 260E4F99-983D-1919-834C-5C42E98E5B2B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success  *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
}

func (s TravelokaIssueCheckResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueCheckResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaIssueCheckResponseBody) GetData() *TravelokaIssueCheckResponseBodyData {
	return s.Data
}

func (s *TravelokaIssueCheckResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaIssueCheckResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaIssueCheckResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaIssueCheckResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaIssueCheckResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueCheckResponseBody) SetData(v *TravelokaIssueCheckResponseBodyData) *TravelokaIssueCheckResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaIssueCheckResponseBody) SetErrorCode(v string) *TravelokaIssueCheckResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaIssueCheckResponseBody) SetErrorMsg(v string) *TravelokaIssueCheckResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaIssueCheckResponseBody) SetRequestId(v string) *TravelokaIssueCheckResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaIssueCheckResponseBody) SetSuccess(v bool) *TravelokaIssueCheckResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaIssueCheckResponseBody) SetTracerId(v string) *TravelokaIssueCheckResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueCheckResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueCheckResponseBodyData struct {
	TracerId *string                                     `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	Booking  *TravelokaIssueCheckResponseBodyDataBooking `json:"booking,omitempty" xml:"booking,omitempty" type:"Struct"`
	// example:
	//
	// ISSUED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaIssueCheckResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueCheckResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaIssueCheckResponseBodyData) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueCheckResponseBodyData) GetBooking() *TravelokaIssueCheckResponseBodyDataBooking {
	return s.Booking
}

func (s *TravelokaIssueCheckResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *TravelokaIssueCheckResponseBodyData) SetTracerId(v string) *TravelokaIssueCheckResponseBodyData {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueCheckResponseBodyData) SetBooking(v *TravelokaIssueCheckResponseBodyDataBooking) *TravelokaIssueCheckResponseBodyData {
	s.Booking = v
	return s
}

func (s *TravelokaIssueCheckResponseBodyData) SetStatus(v string) *TravelokaIssueCheckResponseBodyData {
	s.Status = &v
	return s
}

func (s *TravelokaIssueCheckResponseBodyData) Validate() error {
	if s.Booking != nil {
		if err := s.Booking.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueCheckResponseBodyDataBooking struct {
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// PENDING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaIssueCheckResponseBodyDataBooking) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueCheckResponseBodyDataBooking) GoString() string {
	return s.String()
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) GetStatus() *string {
	return s.Status
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) SetIssuanceId(v string) *TravelokaIssueCheckResponseBodyDataBooking {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) SetStatus(v string) *TravelokaIssueCheckResponseBodyDataBooking {
	s.Status = &v
	return s
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) SetUniqueId(v string) *TravelokaIssueCheckResponseBodyDataBooking {
	s.UniqueId = &v
	return s
}

func (s *TravelokaIssueCheckResponseBodyDataBooking) Validate() error {
	return dara.Validate(s)
}
