// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLatestJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *Job) *GetLatestJobResponseBody
	GetData() *Job
	SetErrorCode(v string) *GetLatestJobResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetLatestJobResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *GetLatestJobResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetLatestJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetLatestJobResponseBody
	GetSuccess() *bool
}

type GetLatestJobResponseBody struct {
	// The most recently deployed instance of the job. This parameter is returned when success is true, and is empty when success is false.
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
	// The business status code, which is uniformly set to 200. The success parameter indicates whether the business request is successful.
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

func (s GetLatestJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLatestJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetLatestJobResponseBody) GetData() *Job {
	return s.Data
}

func (s *GetLatestJobResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetLatestJobResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetLatestJobResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetLatestJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLatestJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetLatestJobResponseBody) SetData(v *Job) *GetLatestJobResponseBody {
	s.Data = v
	return s
}

func (s *GetLatestJobResponseBody) SetErrorCode(v string) *GetLatestJobResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetLatestJobResponseBody) SetErrorMessage(v string) *GetLatestJobResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetLatestJobResponseBody) SetHttpCode(v int32) *GetLatestJobResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetLatestJobResponseBody) SetRequestId(v string) *GetLatestJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLatestJobResponseBody) SetSuccess(v bool) *GetLatestJobResponseBody {
	s.Success = &v
	return s
}

func (s *GetLatestJobResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
