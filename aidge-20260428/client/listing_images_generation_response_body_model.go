// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListingImagesGenerationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListingImagesGenerationResponseBody
	GetCode() *string
	SetData(v *ListingImagesGenerationResponseBodyData) *ListingImagesGenerationResponseBody
	GetData() *ListingImagesGenerationResponseBodyData
	SetMessage(v string) *ListingImagesGenerationResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListingImagesGenerationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListingImagesGenerationResponseBody
	GetSuccess() *bool
}

type ListingImagesGenerationResponseBody struct {
	// The error code. This parameter is not returned when the call is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The asynchronous task submission result.
	Data *ListingImagesGenerationResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message. This parameter is not returned when the call is successful.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// E1AD60F1-BAC7-546B-9533-E7AD02B16E3F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates that all images are generated and delivered without errors. A value of false indicates that the call failed.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListingImagesGenerationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListingImagesGenerationResponseBody) GoString() string {
	return s.String()
}

func (s *ListingImagesGenerationResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListingImagesGenerationResponseBody) GetData() *ListingImagesGenerationResponseBodyData {
	return s.Data
}

func (s *ListingImagesGenerationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListingImagesGenerationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListingImagesGenerationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListingImagesGenerationResponseBody) SetCode(v string) *ListingImagesGenerationResponseBody {
	s.Code = &v
	return s
}

func (s *ListingImagesGenerationResponseBody) SetData(v *ListingImagesGenerationResponseBodyData) *ListingImagesGenerationResponseBody {
	s.Data = v
	return s
}

func (s *ListingImagesGenerationResponseBody) SetMessage(v string) *ListingImagesGenerationResponseBody {
	s.Message = &v
	return s
}

func (s *ListingImagesGenerationResponseBody) SetRequestId(v string) *ListingImagesGenerationResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListingImagesGenerationResponseBody) SetSuccess(v bool) *ListingImagesGenerationResponseBody {
	s.Success = &v
	return s
}

func (s *ListingImagesGenerationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListingImagesGenerationResponseBodyData struct {
	// The asynchronous task ID used to query the task result by calling QueryAsyncTaskResult.
	//
	// example:
	//
	// task_778fa8bd21804828a5d147050e30edac
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ListingImagesGenerationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListingImagesGenerationResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListingImagesGenerationResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *ListingImagesGenerationResponseBodyData) SetTaskId(v string) *ListingImagesGenerationResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *ListingImagesGenerationResponseBodyData) Validate() error {
	return dara.Validate(s)
}
