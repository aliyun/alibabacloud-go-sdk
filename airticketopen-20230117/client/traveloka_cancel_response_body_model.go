// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaCancelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaCancelResponseBodyData) *TravelokaCancelResponseBody
	GetData() *TravelokaCancelResponseBodyData
	SetErrorCode(v string) *TravelokaCancelResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaCancelResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaCancelResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaCancelResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaCancelResponseBody
	GetTracerId() *string
}

type TravelokaCancelResponseBody struct {
	Data *TravelokaCancelResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s TravelokaCancelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaCancelResponseBody) GetData() *TravelokaCancelResponseBodyData {
	return s.Data
}

func (s *TravelokaCancelResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaCancelResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaCancelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaCancelResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaCancelResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaCancelResponseBody) SetData(v *TravelokaCancelResponseBodyData) *TravelokaCancelResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaCancelResponseBody) SetErrorCode(v string) *TravelokaCancelResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaCancelResponseBody) SetErrorMsg(v string) *TravelokaCancelResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaCancelResponseBody) SetRequestId(v string) *TravelokaCancelResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaCancelResponseBody) SetSuccess(v bool) *TravelokaCancelResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaCancelResponseBody) SetTracerId(v string) *TravelokaCancelResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaCancelResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaCancelResponseBodyData struct {
	TracerId             *string   `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	FailedRoomBookingIds []*string `json:"failedRoomBookingIds,omitempty" xml:"failedRoomBookingIds,omitempty" type:"Repeated"`
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// OK
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaCancelResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaCancelResponseBodyData) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaCancelResponseBodyData) GetFailedRoomBookingIds() []*string {
	return s.FailedRoomBookingIds
}

func (s *TravelokaCancelResponseBodyData) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaCancelResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *TravelokaCancelResponseBodyData) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaCancelResponseBodyData) SetTracerId(v string) *TravelokaCancelResponseBodyData {
	s.TracerId = &v
	return s
}

func (s *TravelokaCancelResponseBodyData) SetFailedRoomBookingIds(v []*string) *TravelokaCancelResponseBodyData {
	s.FailedRoomBookingIds = v
	return s
}

func (s *TravelokaCancelResponseBodyData) SetIssuanceId(v string) *TravelokaCancelResponseBodyData {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaCancelResponseBodyData) SetStatus(v string) *TravelokaCancelResponseBodyData {
	s.Status = &v
	return s
}

func (s *TravelokaCancelResponseBodyData) SetUniqueId(v string) *TravelokaCancelResponseBodyData {
	s.UniqueId = &v
	return s
}

func (s *TravelokaCancelResponseBodyData) Validate() error {
	return dara.Validate(s)
}
