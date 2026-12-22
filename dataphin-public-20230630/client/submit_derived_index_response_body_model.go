// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitDerivedIndexResponseBody
	GetCode() *string
	SetData(v *SubmitDerivedIndexResponseBodyData) *SubmitDerivedIndexResponseBody
	GetData() *SubmitDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *SubmitDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SubmitDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *SubmitDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitDerivedIndexResponseBody
	GetSuccess() *bool
}

type SubmitDerivedIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *SubmitDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. For asynchronous operations, refer to Items[].ErrorMessage returned by GetModelAsyncResult for the failure cause of each object.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitDerivedIndexResponseBody) GetData() *SubmitDerivedIndexResponseBodyData {
	return s.Data
}

func (s *SubmitDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SubmitDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitDerivedIndexResponseBody) SetCode(v string) *SubmitDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitDerivedIndexResponseBody) SetData(v *SubmitDerivedIndexResponseBodyData) *SubmitDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *SubmitDerivedIndexResponseBody) SetHttpStatusCode(v int32) *SubmitDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SubmitDerivedIndexResponseBody) SetMessage(v string) *SubmitDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitDerivedIndexResponseBody) SetRequestId(v string) *SubmitDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitDerivedIndexResponseBody) SetSuccess(v bool) *SubmitDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitDerivedIndexResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14136
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s SubmitDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *SubmitDerivedIndexResponseBodyData) SetSubmissionId(v string) *SubmitDerivedIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *SubmitDerivedIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
