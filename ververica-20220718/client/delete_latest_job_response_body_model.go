// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLatestJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *Job) *DeleteLatestJobResponseBody
	GetData() *Job
	SetErrorCode(v string) *DeleteLatestJobResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DeleteLatestJobResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *DeleteLatestJobResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteLatestJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteLatestJobResponseBody
	GetSuccess() *bool
}

type DeleteLatestJobResponseBody struct {
	// The most recently deployed instance of the deleted job. This parameter is returned when success is true, and is empty when success is false.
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
	// The business status code, which is uniformly 200. The success parameter indicates whether the request is successful.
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
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteLatestJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteLatestJobResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteLatestJobResponseBody) GetData() *Job {
	return s.Data
}

func (s *DeleteLatestJobResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteLatestJobResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DeleteLatestJobResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteLatestJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteLatestJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteLatestJobResponseBody) SetData(v *Job) *DeleteLatestJobResponseBody {
	s.Data = v
	return s
}

func (s *DeleteLatestJobResponseBody) SetErrorCode(v string) *DeleteLatestJobResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteLatestJobResponseBody) SetErrorMessage(v string) *DeleteLatestJobResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DeleteLatestJobResponseBody) SetHttpCode(v int32) *DeleteLatestJobResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteLatestJobResponseBody) SetRequestId(v string) *DeleteLatestJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteLatestJobResponseBody) SetSuccess(v bool) *DeleteLatestJobResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteLatestJobResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
