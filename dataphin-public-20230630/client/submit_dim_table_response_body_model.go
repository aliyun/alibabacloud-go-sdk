// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitDimTableResponseBody
	GetCode() *string
	SetData(v *SubmitDimTableResponseBodyData) *SubmitDimTableResponseBody
	GetData() *SubmitDimTableResponseBodyData
	SetHttpStatusCode(v int32) *SubmitDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SubmitDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *SubmitDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitDimTableResponseBody
	GetSuccess() *bool
}

type SubmitDimTableResponseBody struct {
	// The result code of the request. If the request fails, check the Message parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call the GetModelAsyncResult operation to query the final status.
	Data *SubmitDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation is determined by the Success parameter and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request result. For asynchronous operations, refer to the Items[].ErrorMessage field returned by the GetModelAsyncResult operation for the failure cause of each object.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check the Code and Message parameters. After an asynchronous operation is accepted, you must query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitDimTableResponseBody) GetData() *SubmitDimTableResponseBodyData {
	return s.Data
}

func (s *SubmitDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SubmitDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitDimTableResponseBody) SetCode(v string) *SubmitDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitDimTableResponseBody) SetData(v *SubmitDimTableResponseBodyData) *SubmitDimTableResponseBody {
	s.Data = v
	return s
}

func (s *SubmitDimTableResponseBody) SetHttpStatusCode(v int32) *SubmitDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SubmitDimTableResponseBody) SetMessage(v string) *SubmitDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitDimTableResponseBody) SetRequestId(v string) *SubmitDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitDimTableResponseBody) SetSuccess(v bool) *SubmitDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitDimTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and the subsequent characters intact, and pass the value along with the original ProjectId, tenant, and operating user to the GetModelAsyncResult operation.
	//
	// example:
	//
	// S_7357552796680960
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s SubmitDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitDimTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *SubmitDimTableResponseBodyData) SetSubmissionId(v string) *SubmitDimTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *SubmitDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
