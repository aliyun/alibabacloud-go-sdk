// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTelemetryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DisableTelemetryResponseBody
	GetCode() *string
	SetErrorMessage(v string) *DisableTelemetryResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *DisableTelemetryResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DisableTelemetryResponseBody
	GetSuccess() *bool
}

type DisableTelemetryResponseBody struct {
	// The business error code. This parameter is usually empty or not returned when the request is successful.
	//
	// example:
	//
	// Telemetry.InvalidParams
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business error message. This parameter is usually empty or not returned when the request is successful. The specific language is affected by `locale`.
	//
	// example:
	//
	// Invalid request parameters
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// example:
	//
	// 01A1F397-6D12-12CF-9575-FF4383C5EA11
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was processed successfully. `true`: Success. `false`: Failure.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DisableTelemetryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableTelemetryResponseBody) GoString() string {
	return s.String()
}

func (s *DisableTelemetryResponseBody) GetCode() *string {
	return s.Code
}

func (s *DisableTelemetryResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DisableTelemetryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableTelemetryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DisableTelemetryResponseBody) SetCode(v string) *DisableTelemetryResponseBody {
	s.Code = &v
	return s
}

func (s *DisableTelemetryResponseBody) SetErrorMessage(v string) *DisableTelemetryResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DisableTelemetryResponseBody) SetRequestId(v string) *DisableTelemetryResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableTelemetryResponseBody) SetSuccess(v bool) *DisableTelemetryResponseBody {
	s.Success = &v
	return s
}

func (s *DisableTelemetryResponseBody) Validate() error {
	return dara.Validate(s)
}
