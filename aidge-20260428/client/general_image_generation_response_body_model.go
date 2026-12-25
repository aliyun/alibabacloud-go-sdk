// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGeneralImageGenerationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GeneralImageGenerationResponseBody
	GetCode() *string
	SetData(v *GeneralImageGenerationResponseBodyData) *GeneralImageGenerationResponseBody
	GetData() *GeneralImageGenerationResponseBodyData
	SetMessage(v string) *GeneralImageGenerationResponseBody
	GetMessage() *string
	SetRequestId(v string) *GeneralImageGenerationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GeneralImageGenerationResponseBody
	GetSuccess() *bool
}

type GeneralImageGenerationResponseBody struct {
	// The status code, such as success.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The submission result of the asynchronous task.
	//
	// example:
	//
	// "Data": {
	//
	//     "Status": "COMPLETED",
	//
	//     "UsageMap": {
	//
	//       "OutputProcessedImageCount": 1,
	//
	//       "InputProcessedImageCount": 1,
	//
	//       "Mode": "lite",
	//
	//       "Resolution": "1K"
	//
	//     },
	Data *GeneralImageGenerationResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message. This parameter is not returned for normal calls.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to identify a unique request call.
	//
	// example:
	//
	// E1AD60F1-BAC7-546B-9533-E7AD02B16E3F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GeneralImageGenerationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GeneralImageGenerationResponseBody) GoString() string {
	return s.String()
}

func (s *GeneralImageGenerationResponseBody) GetCode() *string {
	return s.Code
}

func (s *GeneralImageGenerationResponseBody) GetData() *GeneralImageGenerationResponseBodyData {
	return s.Data
}

func (s *GeneralImageGenerationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GeneralImageGenerationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GeneralImageGenerationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GeneralImageGenerationResponseBody) SetCode(v string) *GeneralImageGenerationResponseBody {
	s.Code = &v
	return s
}

func (s *GeneralImageGenerationResponseBody) SetData(v *GeneralImageGenerationResponseBodyData) *GeneralImageGenerationResponseBody {
	s.Data = v
	return s
}

func (s *GeneralImageGenerationResponseBody) SetMessage(v string) *GeneralImageGenerationResponseBody {
	s.Message = &v
	return s
}

func (s *GeneralImageGenerationResponseBody) SetRequestId(v string) *GeneralImageGenerationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GeneralImageGenerationResponseBody) SetSuccess(v bool) *GeneralImageGenerationResponseBody {
	s.Success = &v
	return s
}

func (s *GeneralImageGenerationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GeneralImageGenerationResponseBodyData struct {
	// The ID of the asynchronous task, which is used to query the task result by calling QueryAsyncTaskResult.
	//
	// example:
	//
	// task_778fa8bd21804828a5d147050e30edac
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GeneralImageGenerationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GeneralImageGenerationResponseBodyData) GoString() string {
	return s.String()
}

func (s *GeneralImageGenerationResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GeneralImageGenerationResponseBodyData) SetTaskId(v string) *GeneralImageGenerationResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GeneralImageGenerationResponseBodyData) Validate() error {
	return dara.Validate(s)
}
