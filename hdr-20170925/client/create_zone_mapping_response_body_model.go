// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateZoneMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateZoneMappingResponseBody
	GetCode() *string
	SetMessage(v string) *CreateZoneMappingResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateZoneMappingResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateZoneMappingResponseBody
	GetSuccess() *bool
	SetZoneMappingId(v string) *CreateZoneMappingResponseBody
	GetZoneMappingId() *string
}

type CreateZoneMappingResponseBody struct {
	// The return code. The value is 200 if the call is successful, or a numeric string representing the error code if the call fails.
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
	// Indicates whether the call was successful. If the value is false, the gateway maps the response to an API error based on Code and Message.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the zone mapping.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s CreateZoneMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateZoneMappingResponseBody) GoString() string {
	return s.String()
}

func (s *CreateZoneMappingResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateZoneMappingResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateZoneMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateZoneMappingResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateZoneMappingResponseBody) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *CreateZoneMappingResponseBody) SetCode(v string) *CreateZoneMappingResponseBody {
	s.Code = &v
	return s
}

func (s *CreateZoneMappingResponseBody) SetMessage(v string) *CreateZoneMappingResponseBody {
	s.Message = &v
	return s
}

func (s *CreateZoneMappingResponseBody) SetRequestId(v string) *CreateZoneMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateZoneMappingResponseBody) SetSuccess(v bool) *CreateZoneMappingResponseBody {
	s.Success = &v
	return s
}

func (s *CreateZoneMappingResponseBody) SetZoneMappingId(v string) *CreateZoneMappingResponseBody {
	s.ZoneMappingId = &v
	return s
}

func (s *CreateZoneMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
