// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationGenerativeAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ImageTranslationGenerativeAsyncResponseBody
	GetCode() *string
	SetData(v *ImageTranslationGenerativeAsyncResponseBodyData) *ImageTranslationGenerativeAsyncResponseBody
	GetData() *ImageTranslationGenerativeAsyncResponseBodyData
	SetMessage(v string) *ImageTranslationGenerativeAsyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *ImageTranslationGenerativeAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ImageTranslationGenerativeAsyncResponseBody
	GetSuccess() *bool
}

type ImageTranslationGenerativeAsyncResponseBody struct {
	// The response code. A value of success indicates that the call is successful. For other values, see Error codes.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The submission result of the generative image translation asynchronous task.
	Data *ImageTranslationGenerativeAsyncResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned message. If the call is successful, Success is returned. If an error occurs, the specific error message is returned.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which uniquely identifies the API request.
	//
	// example:
	//
	// E1AD60F1-BAC7-546B-9533-E7B16E3F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values: true and false.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ImageTranslationGenerativeAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationGenerativeAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *ImageTranslationGenerativeAsyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *ImageTranslationGenerativeAsyncResponseBody) GetData() *ImageTranslationGenerativeAsyncResponseBodyData {
	return s.Data
}

func (s *ImageTranslationGenerativeAsyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ImageTranslationGenerativeAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ImageTranslationGenerativeAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ImageTranslationGenerativeAsyncResponseBody) SetCode(v string) *ImageTranslationGenerativeAsyncResponseBody {
	s.Code = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBody) SetData(v *ImageTranslationGenerativeAsyncResponseBodyData) *ImageTranslationGenerativeAsyncResponseBody {
	s.Data = v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBody) SetMessage(v string) *ImageTranslationGenerativeAsyncResponseBody {
	s.Message = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBody) SetRequestId(v string) *ImageTranslationGenerativeAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBody) SetSuccess(v bool) *ImageTranslationGenerativeAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ImageTranslationGenerativeAsyncResponseBodyData struct {
	// The ID of the asynchronous task, which is used to query the task result by calling the QueryAsyncTaskResult operation.
	//
	// example:
	//
	// TID_550e8400-e29b-41d4-a716-446655440000
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ImageTranslationGenerativeAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationGenerativeAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *ImageTranslationGenerativeAsyncResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *ImageTranslationGenerativeAsyncResponseBodyData) SetTaskId(v string) *ImageTranslationGenerativeAsyncResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
