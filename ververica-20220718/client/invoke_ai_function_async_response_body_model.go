// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeAiFunctionAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *InvokeAiFunctionAsyncResponseBodyData) *InvokeAiFunctionAsyncResponseBody
	GetData() *InvokeAiFunctionAsyncResponseBodyData
	SetErrorCode(v string) *InvokeAiFunctionAsyncResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *InvokeAiFunctionAsyncResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *InvokeAiFunctionAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *InvokeAiFunctionAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *InvokeAiFunctionAsyncResponseBody
	GetSuccess() *bool
}

type InvokeAiFunctionAsyncResponseBody struct {
	Data         *InvokeAiFunctionAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode    *string                                `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMessage *string                                `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	HttpCode     *int32                                 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId    *string                                `json:"requestId,omitempty" xml:"requestId,omitempty"`
	Success      *bool                                  `json:"success,omitempty" xml:"success,omitempty"`
}

func (s InvokeAiFunctionAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InvokeAiFunctionAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *InvokeAiFunctionAsyncResponseBody) GetData() *InvokeAiFunctionAsyncResponseBodyData {
	return s.Data
}

func (s *InvokeAiFunctionAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *InvokeAiFunctionAsyncResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *InvokeAiFunctionAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *InvokeAiFunctionAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InvokeAiFunctionAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *InvokeAiFunctionAsyncResponseBody) SetData(v *InvokeAiFunctionAsyncResponseBodyData) *InvokeAiFunctionAsyncResponseBody {
	s.Data = v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) SetErrorCode(v string) *InvokeAiFunctionAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) SetErrorMessage(v string) *InvokeAiFunctionAsyncResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) SetHttpCode(v int32) *InvokeAiFunctionAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) SetRequestId(v string) *InvokeAiFunctionAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) SetSuccess(v bool) *InvokeAiFunctionAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type InvokeAiFunctionAsyncResponseBodyData struct {
	Dt        *string `json:"dt,omitempty" xml:"dt,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s InvokeAiFunctionAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s InvokeAiFunctionAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *InvokeAiFunctionAsyncResponseBodyData) GetDt() *string {
	return s.Dt
}

func (s *InvokeAiFunctionAsyncResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *InvokeAiFunctionAsyncResponseBodyData) SetDt(v string) *InvokeAiFunctionAsyncResponseBodyData {
	s.Dt = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBodyData) SetRequestId(v string) *InvokeAiFunctionAsyncResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *InvokeAiFunctionAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
