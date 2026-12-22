// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAtomicIndexResponseBody
	GetCode() *string
	SetData(v *DeleteAtomicIndexResponseBodyData) *DeleteAtomicIndexResponseBody
	GetData() *DeleteAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *DeleteAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteAtomicIndexResponseBody
	GetSuccess() *bool
}

type DeleteAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. Business success is determined by Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request result. For asynchronous operations, refer to Items[].ErrorMessage returned by GetModelAsyncResult for the failure cause of each object.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must still query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAtomicIndexResponseBody) GetData() *DeleteAtomicIndexResponseBodyData {
	return s.Data
}

func (s *DeleteAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteAtomicIndexResponseBody) SetCode(v string) *DeleteAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAtomicIndexResponseBody) SetData(v *DeleteAtomicIndexResponseBodyData) *DeleteAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *DeleteAtomicIndexResponseBody) SetHttpStatusCode(v int32) *DeleteAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteAtomicIndexResponseBody) SetMessage(v string) *DeleteAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAtomicIndexResponseBody) SetRequestId(v string) *DeleteAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAtomicIndexResponseBody) SetSuccess(v bool) *DeleteAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAtomicIndexResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14148
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteAtomicIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteAtomicIndexResponseBodyData) SetSubmissionId(v string) *DeleteAtomicIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
