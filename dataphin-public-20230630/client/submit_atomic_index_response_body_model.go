// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitAtomicIndexResponseBody
	GetCode() *string
	SetData(v *SubmitAtomicIndexResponseBodyData) *SubmitAtomicIndexResponseBody
	GetData() *SubmitAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *SubmitAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SubmitAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *SubmitAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitAtomicIndexResponseBody
	GetSuccess() *bool
}

type SubmitAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check the Message field to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call the GetModelAsyncResult operation to query the final status.
	Data *SubmitAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. For asynchronous operations, refer to the Items[].ErrorMessage field returned by the GetModelAsyncResult operation for the failure cause of each object.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of the request. Provide this value when you troubleshoot API errors. Do not use this value as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check the Code and Message fields. After an asynchronous operation is accepted, you must query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitAtomicIndexResponseBody) GetData() *SubmitAtomicIndexResponseBodyData {
	return s.Data
}

func (s *SubmitAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SubmitAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitAtomicIndexResponseBody) SetCode(v string) *SubmitAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitAtomicIndexResponseBody) SetData(v *SubmitAtomicIndexResponseBodyData) *SubmitAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *SubmitAtomicIndexResponseBody) SetHttpStatusCode(v int32) *SubmitAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SubmitAtomicIndexResponseBody) SetMessage(v string) *SubmitAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitAtomicIndexResponseBody) SetRequestId(v string) *SubmitAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitAtomicIndexResponseBody) SetSuccess(v bool) *SubmitAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitAtomicIndexResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and the subsequent characters intact, and pass them along with the original ProjectId, tenant, and operating user to the GetModelAsyncResult operation.
	//
	// example:
	//
	// S_7357553079284480
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s SubmitAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitAtomicIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *SubmitAtomicIndexResponseBodyData) SetSubmissionId(v string) *SubmitAtomicIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *SubmitAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
