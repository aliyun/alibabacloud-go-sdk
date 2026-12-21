// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetError(v *OpenServiceResponseBodyError) *OpenServiceResponseBody
	GetError() *OpenServiceResponseBodyError
	SetOrderId(v string) *OpenServiceResponseBody
	GetOrderId() *string
	SetSpInstanceId(v string) *OpenServiceResponseBody
	GetSpInstanceId() *string
	SetStatus(v string) *OpenServiceResponseBody
	GetStatus() *string
}

type OpenServiceResponseBody struct {
	// The details of a non-2xx error response. This field is mutually exclusive with the status, orderId, and spInstanceId fields in a normal response.
	Error *OpenServiceResponseBodyError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The order ID returned when the status is OPENING or ACTIVE. This field is omitted for other statuses and has no default value.
	//
	// example:
	//
	// 2000000000000001
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
	// The ID of the service instance.
	//
	// example:
	//
	// sp-example-001
	SpInstanceId *string `json:"spInstanceId,omitempty" xml:"spInstanceId,omitempty"`
	// The service activation status.
	//
	// This parameter is required.
	//
	// example:
	//
	// OPENING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s OpenServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenServiceResponseBody) GetError() *OpenServiceResponseBodyError {
	return s.Error
}

func (s *OpenServiceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *OpenServiceResponseBody) GetSpInstanceId() *string {
	return s.SpInstanceId
}

func (s *OpenServiceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *OpenServiceResponseBody) SetError(v *OpenServiceResponseBodyError) *OpenServiceResponseBody {
	s.Error = v
	return s
}

func (s *OpenServiceResponseBody) SetOrderId(v string) *OpenServiceResponseBody {
	s.OrderId = &v
	return s
}

func (s *OpenServiceResponseBody) SetSpInstanceId(v string) *OpenServiceResponseBody {
	s.SpInstanceId = &v
	return s
}

func (s *OpenServiceResponseBody) SetStatus(v string) *OpenServiceResponseBody {
	s.Status = &v
	return s
}

func (s *OpenServiceResponseBody) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OpenServiceResponseBodyError struct {
	// The error code that can be recognized by programs.
	//
	// This parameter is required.
	//
	// example:
	//
	// INVALID_REQUEST
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The error message.
	//
	// This parameter is required.
	//
	// example:
	//
	// invalid request
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID of the current call.
	//
	// This parameter is required.
	//
	// example:
	//
	// open-service-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s OpenServiceResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceResponseBodyError) GoString() string {
	return s.String()
}

func (s *OpenServiceResponseBodyError) GetCode() *string {
	return s.Code
}

func (s *OpenServiceResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *OpenServiceResponseBodyError) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenServiceResponseBodyError) SetCode(v string) *OpenServiceResponseBodyError {
	s.Code = &v
	return s
}

func (s *OpenServiceResponseBodyError) SetMessage(v string) *OpenServiceResponseBodyError {
	s.Message = &v
	return s
}

func (s *OpenServiceResponseBodyError) SetRequestId(v string) *OpenServiceResponseBodyError {
	s.RequestId = &v
	return s
}

func (s *OpenServiceResponseBodyError) Validate() error {
	return dara.Validate(s)
}
