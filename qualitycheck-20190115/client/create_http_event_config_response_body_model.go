// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateHttpEventConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateHttpEventConfigResponseBody
	GetCode() *string
	SetData(v string) *CreateHttpEventConfigResponseBody
	GetData() *string
	SetMessage(v string) *CreateHttpEventConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateHttpEventConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateHttpEventConfigResponseBody
	GetSuccess() *bool
}

type CreateHttpEventConfigResponseBody struct {
	// The result code. A value of 200 indicates success, and other values indicate failure. You can use this code to determine the cause of the failure.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The configuration ID returned after the configuration is successfully created.
	//
	// example:
	//
	// 1
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The error details returned when the request fails, or "successful" when the request succeeds.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 9987D326-83D9-4A42-B9A5-0B27F9B40539
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success, and a value of false or null indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateHttpEventConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateHttpEventConfigResponseBody) GoString() string {
	return s.String()
}

func (s *CreateHttpEventConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateHttpEventConfigResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateHttpEventConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateHttpEventConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateHttpEventConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateHttpEventConfigResponseBody) SetCode(v string) *CreateHttpEventConfigResponseBody {
	s.Code = &v
	return s
}

func (s *CreateHttpEventConfigResponseBody) SetData(v string) *CreateHttpEventConfigResponseBody {
	s.Data = &v
	return s
}

func (s *CreateHttpEventConfigResponseBody) SetMessage(v string) *CreateHttpEventConfigResponseBody {
	s.Message = &v
	return s
}

func (s *CreateHttpEventConfigResponseBody) SetRequestId(v string) *CreateHttpEventConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateHttpEventConfigResponseBody) SetSuccess(v bool) *CreateHttpEventConfigResponseBody {
	s.Success = &v
	return s
}

func (s *CreateHttpEventConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
