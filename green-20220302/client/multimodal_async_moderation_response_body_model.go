// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMultimodalAsyncModerationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *MultimodalAsyncModerationResponseBody
	GetCode() *int32
	SetData(v *MultimodalAsyncModerationResponseBodyData) *MultimodalAsyncModerationResponseBody
	GetData() *MultimodalAsyncModerationResponseBodyData
	SetMsg(v string) *MultimodalAsyncModerationResponseBody
	GetMsg() *string
	SetRequestId(v string) *MultimodalAsyncModerationResponseBody
	GetRequestId() *string
}

type MultimodalAsyncModerationResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *MultimodalAsyncModerationResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The response message for the request.
	//
	// example:
	//
	// OK
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// Id of the request
	//
	// example:
	//
	// AAAAAA-BBBB-CCCCC-DDDD-EEEEEEEE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s MultimodalAsyncModerationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MultimodalAsyncModerationResponseBody) GoString() string {
	return s.String()
}

func (s *MultimodalAsyncModerationResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *MultimodalAsyncModerationResponseBody) GetData() *MultimodalAsyncModerationResponseBodyData {
	return s.Data
}

func (s *MultimodalAsyncModerationResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *MultimodalAsyncModerationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MultimodalAsyncModerationResponseBody) SetCode(v int32) *MultimodalAsyncModerationResponseBody {
	s.Code = &v
	return s
}

func (s *MultimodalAsyncModerationResponseBody) SetData(v *MultimodalAsyncModerationResponseBodyData) *MultimodalAsyncModerationResponseBody {
	s.Data = v
	return s
}

func (s *MultimodalAsyncModerationResponseBody) SetMsg(v string) *MultimodalAsyncModerationResponseBody {
	s.Msg = &v
	return s
}

func (s *MultimodalAsyncModerationResponseBody) SetRequestId(v string) *MultimodalAsyncModerationResponseBody {
	s.RequestId = &v
	return s
}

func (s *MultimodalAsyncModerationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MultimodalAsyncModerationResponseBodyData struct {
	// The value of the dataId parameter passed in the API request. If this parameter is not specified in the request, this field is not returned.
	//
	// example:
	//
	// 26769ada6e264e7ba9aa048241e12be9
	DataId *string `json:"DataId,omitempty" xml:"DataId,omitempty"`
	// The ReqId field returned by the enhanced asynchronous URL moderation API. This field is active and supports Field-specific search to query the moderation result.
	//
	// example:
	//
	// A07B3DB9-D762-5C56-95B1-8EC55CF176D2
	ReqId *string `json:"ReqId,omitempty" xml:"ReqId,omitempty"`
}

func (s MultimodalAsyncModerationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s MultimodalAsyncModerationResponseBodyData) GoString() string {
	return s.String()
}

func (s *MultimodalAsyncModerationResponseBodyData) GetDataId() *string {
	return s.DataId
}

func (s *MultimodalAsyncModerationResponseBodyData) GetReqId() *string {
	return s.ReqId
}

func (s *MultimodalAsyncModerationResponseBodyData) SetDataId(v string) *MultimodalAsyncModerationResponseBodyData {
	s.DataId = &v
	return s
}

func (s *MultimodalAsyncModerationResponseBodyData) SetReqId(v string) *MultimodalAsyncModerationResponseBodyData {
	s.ReqId = &v
	return s
}

func (s *MultimodalAsyncModerationResponseBodyData) Validate() error {
	return dara.Validate(s)
}
