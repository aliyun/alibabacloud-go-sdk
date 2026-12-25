// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceReportTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *DeleteResourceReportTaskResponseBody
	GetCode() *int32
	SetMessage(v string) *DeleteResourceReportTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteResourceReportTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteResourceReportTaskResponseBody
	GetSuccess() *bool
}

type DeleteResourceReportTaskResponseBody struct {
	// The status code in the response body. The value is `200` if the deletion is successful.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message returned when the deletion fails. If the task is running, the error message is `Status.Running`.
	//
	// example:
	//
	// Status.Running
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the API request.
	//
	// example:
	//
	// 63A4D7F2-BC91-4E28-9D37-A18F5B20C6E4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the deletion was successful. A value of `true` indicates that the deletion was successful, and a value of `false` indicates that the deletion failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteResourceReportTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceReportTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteResourceReportTaskResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *DeleteResourceReportTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteResourceReportTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteResourceReportTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteResourceReportTaskResponseBody) SetCode(v int32) *DeleteResourceReportTaskResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteResourceReportTaskResponseBody) SetMessage(v string) *DeleteResourceReportTaskResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteResourceReportTaskResponseBody) SetRequestId(v string) *DeleteResourceReportTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteResourceReportTaskResponseBody) SetSuccess(v bool) *DeleteResourceReportTaskResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteResourceReportTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
