// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBulkRoomListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaBulkRoomListResponseBodyData) *TravelokaBulkRoomListResponseBody
	GetData() *TravelokaBulkRoomListResponseBodyData
	SetErrorCode(v string) *TravelokaBulkRoomListResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaBulkRoomListResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaBulkRoomListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaBulkRoomListResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaBulkRoomListResponseBody
	GetTracerId() *string
}

type TravelokaBulkRoomListResponseBody struct {
	Data *TravelokaBulkRoomListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// CityCodeRequired
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 城市编码不能为空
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

func (s TravelokaBulkRoomListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBulkRoomListResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaBulkRoomListResponseBody) GetData() *TravelokaBulkRoomListResponseBodyData {
	return s.Data
}

func (s *TravelokaBulkRoomListResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaBulkRoomListResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaBulkRoomListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaBulkRoomListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaBulkRoomListResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBulkRoomListResponseBody) SetData(v *TravelokaBulkRoomListResponseBodyData) *TravelokaBulkRoomListResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) SetErrorCode(v string) *TravelokaBulkRoomListResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) SetErrorMsg(v string) *TravelokaBulkRoomListResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) SetRequestId(v string) *TravelokaBulkRoomListResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) SetSuccess(v bool) *TravelokaBulkRoomListResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) SetTracerId(v string) *TravelokaBulkRoomListResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaBulkRoomListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBulkRoomListResponseBodyData struct {
	Results map[string][]*DataResultsValue `json:"results,omitempty" xml:"results,omitempty"`
}

func (s TravelokaBulkRoomListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBulkRoomListResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaBulkRoomListResponseBodyData) GetResults() map[string][]*DataResultsValue {
	return s.Results
}

func (s *TravelokaBulkRoomListResponseBodyData) SetResults(v map[string][]*DataResultsValue) *TravelokaBulkRoomListResponseBodyData {
	s.Results = v
	return s
}

func (s *TravelokaBulkRoomListResponseBodyData) Validate() error {
	return dara.Validate(s)
}
