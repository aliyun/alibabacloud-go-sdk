// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVideoGenerationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *VideoGenerationResponseBody
	GetCode() *string
	SetData(v *VideoGenerationResponseBodyData) *VideoGenerationResponseBody
	GetData() *VideoGenerationResponseBodyData
	SetMessage(v string) *VideoGenerationResponseBody
	GetMessage() *string
	SetRequestId(v string) *VideoGenerationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *VideoGenerationResponseBody
	GetSuccess() *bool
}

type VideoGenerationResponseBody struct {
	// The response code. A value of success indicates that the call is successful, and a value of failed indicates that the call fails.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The struct information of the returned result.
	Data *VideoGenerationResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The returned message. An error message is returned when the call fails.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to identify a unique request call.
	//
	// example:
	//
	// 70CBEFDF-BB17-1EB3-8A21-569F3124738F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s VideoGenerationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VideoGenerationResponseBody) GoString() string {
	return s.String()
}

func (s *VideoGenerationResponseBody) GetCode() *string {
	return s.Code
}

func (s *VideoGenerationResponseBody) GetData() *VideoGenerationResponseBodyData {
	return s.Data
}

func (s *VideoGenerationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *VideoGenerationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VideoGenerationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *VideoGenerationResponseBody) SetCode(v string) *VideoGenerationResponseBody {
	s.Code = &v
	return s
}

func (s *VideoGenerationResponseBody) SetData(v *VideoGenerationResponseBodyData) *VideoGenerationResponseBody {
	s.Data = v
	return s
}

func (s *VideoGenerationResponseBody) SetMessage(v string) *VideoGenerationResponseBody {
	s.Message = &v
	return s
}

func (s *VideoGenerationResponseBody) SetRequestId(v string) *VideoGenerationResponseBody {
	s.RequestId = &v
	return s
}

func (s *VideoGenerationResponseBody) SetSuccess(v bool) *VideoGenerationResponseBody {
	s.Success = &v
	return s
}

func (s *VideoGenerationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VideoGenerationResponseBodyData struct {
	// The downstream task ID.
	//
	// example:
	//
	// 778fa8bd21804828a5d147050e30edac
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The metering and usage information. For the camera_motion mode, ProcessedVideoDurationSeconds indicates the total duration of the actually generated video: 5 seconds when a single stream is successfully generated, and 10 seconds when both streams are successfully generated. It is not calculated based on the value of Output.Duration in the request.
	//
	// example:
	//
	// {"ProcessedVideoDurationSeconds":10}
	UsageMap map[string]*int64 `json:"UsageMap,omitempty" xml:"UsageMap,omitempty"`
}

func (s VideoGenerationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s VideoGenerationResponseBodyData) GoString() string {
	return s.String()
}

func (s *VideoGenerationResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *VideoGenerationResponseBodyData) GetUsageMap() map[string]*int64 {
	return s.UsageMap
}

func (s *VideoGenerationResponseBodyData) SetTaskId(v string) *VideoGenerationResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *VideoGenerationResponseBodyData) SetUsageMap(v map[string]*int64) *VideoGenerationResponseBodyData {
	s.UsageMap = v
	return s
}

func (s *VideoGenerationResponseBodyData) Validate() error {
	return dara.Validate(s)
}
