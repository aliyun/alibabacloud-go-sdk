// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopLatestJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *Job) *StopLatestJobResponseBody
	GetData() *Job
	SetErrorCode(v string) *StopLatestJobResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *StopLatestJobResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *StopLatestJobResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *StopLatestJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *StopLatestJobResponseBody
	GetSuccess() *bool
}

type StopLatestJobResponseBody struct {
	// The most recently deployed instance of the stopped job. This parameter is returned when success is true, and is empty when success is false.
	Data *Job `json:"data,omitempty" xml:"data,omitempty"`
	// The business error code. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The business error message. This parameter is not empty when success is false, and is empty when success is true.
	//
	// example:
	//
	// ""
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is uniformly set to 200. The success field indicates whether the business request is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CBC799F0-AS7S-1D30-8A4F-882ED4DD****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the business request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s StopLatestJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopLatestJobResponseBody) GoString() string {
	return s.String()
}

func (s *StopLatestJobResponseBody) GetData() *Job {
	return s.Data
}

func (s *StopLatestJobResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *StopLatestJobResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *StopLatestJobResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *StopLatestJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopLatestJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *StopLatestJobResponseBody) SetData(v *Job) *StopLatestJobResponseBody {
	s.Data = v
	return s
}

func (s *StopLatestJobResponseBody) SetErrorCode(v string) *StopLatestJobResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *StopLatestJobResponseBody) SetErrorMessage(v string) *StopLatestJobResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *StopLatestJobResponseBody) SetHttpCode(v int32) *StopLatestJobResponseBody {
	s.HttpCode = &v
	return s
}

func (s *StopLatestJobResponseBody) SetRequestId(v string) *StopLatestJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopLatestJobResponseBody) SetSuccess(v bool) *StopLatestJobResponseBody {
	s.Success = &v
	return s
}

func (s *StopLatestJobResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
