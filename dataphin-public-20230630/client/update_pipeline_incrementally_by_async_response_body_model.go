// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePipelineIncrementallyByAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetCode() *string
	SetData(v int64) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetData() *int64
	SetHttpStatusCode(v int32) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdatePipelineIncrementallyByAsyncResponseBody
	GetSuccess() *bool
}

type UpdatePipelineIncrementallyByAsyncResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The asynchronous operation ID. Use this value as the AsyncId for GetPipelineAsyncResult to query the processing result. RUNNING indicates that the operation is still being executed, SUCCESS indicates success, and FAILED indicates failure. If the operation fails, check ErrorCode and ErrorMessage. Do not use this ID as a submission record ID.
	//
	// example:
	//
	// 56789
	Data *int64 `json:"Data,omitempty" xml:"Data,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Invalid parameter
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdatePipelineIncrementallyByAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdatePipelineIncrementallyByAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetData() *int64 {
	return s.Data
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetCode(v string) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.Code = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetData(v int64) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.Data = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetHttpStatusCode(v int32) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetMessage(v string) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.Message = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetRequestId(v string) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) SetSuccess(v bool) *UpdatePipelineIncrementallyByAsyncResponseBody {
	s.Success = &v
	return s
}

func (s *UpdatePipelineIncrementallyByAsyncResponseBody) Validate() error {
	return dara.Validate(s)
}
