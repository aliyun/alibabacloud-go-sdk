// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDrSitePairResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateDrSitePairResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateDrSitePairResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateDrSitePairResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateDrSitePairResponseBody
	GetSuccess() *bool
}

type UpdateDrSitePairResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string corresponding to the error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message. The value is successful if the call is successful, or the error description if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID. This ID is generated and passed through by the POP gateway for troubleshooting.
	//
	// example:
	//
	// 01A20C92-85F8-8883-9741-74FFCEA51C9B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If the value is false, the gateway maps the Code and Message to an API error.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateDrSitePairResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDrSitePairResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDrSitePairResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateDrSitePairResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateDrSitePairResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDrSitePairResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateDrSitePairResponseBody) SetCode(v string) *UpdateDrSitePairResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateDrSitePairResponseBody) SetMessage(v string) *UpdateDrSitePairResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateDrSitePairResponseBody) SetRequestId(v string) *UpdateDrSitePairResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDrSitePairResponseBody) SetSuccess(v bool) *UpdateDrSitePairResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateDrSitePairResponseBody) Validate() error {
	return dara.Validate(s)
}
