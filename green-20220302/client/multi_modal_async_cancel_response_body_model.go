// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMultiModalAsyncCancelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *MultiModalAsyncCancelResponseBody
	GetCode() *int32
	SetMsg(v string) *MultiModalAsyncCancelResponseBody
	GetMsg() *string
	SetRequestId(v string) *MultiModalAsyncCancelResponseBody
	GetRequestId() *string
}

type MultiModalAsyncCancelResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response message for the current request.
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

func (s MultiModalAsyncCancelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MultiModalAsyncCancelResponseBody) GoString() string {
	return s.String()
}

func (s *MultiModalAsyncCancelResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *MultiModalAsyncCancelResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *MultiModalAsyncCancelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MultiModalAsyncCancelResponseBody) SetCode(v int32) *MultiModalAsyncCancelResponseBody {
	s.Code = &v
	return s
}

func (s *MultiModalAsyncCancelResponseBody) SetMsg(v string) *MultiModalAsyncCancelResponseBody {
	s.Msg = &v
	return s
}

func (s *MultiModalAsyncCancelResponseBody) SetRequestId(v string) *MultiModalAsyncCancelResponseBody {
	s.RequestId = &v
	return s
}

func (s *MultiModalAsyncCancelResponseBody) Validate() error {
	return dara.Validate(s)
}
