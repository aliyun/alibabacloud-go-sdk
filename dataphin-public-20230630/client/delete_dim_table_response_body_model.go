// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteDimTableResponseBody
	GetCode() *string
	SetData(v *DeleteDimTableResponseBodyData) *DeleteDimTableResponseBody
	GetData() *DeleteDimTableResponseBodyData
	SetHttpStatusCode(v int32) *DeleteDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteDimTableResponseBody
	GetSuccess() *bool
}

type DeleteDimTableResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. For asynchronous operations, refer to Items[].ErrorMessage returned by GetModelAsyncResult for the failure reasons of each object.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. For asynchronous operations, you must query the final status after the request is accepted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteDimTableResponseBody) GetData() *DeleteDimTableResponseBodyData {
	return s.Data
}

func (s *DeleteDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteDimTableResponseBody) SetCode(v string) *DeleteDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteDimTableResponseBody) SetData(v *DeleteDimTableResponseBodyData) *DeleteDimTableResponseBody {
	s.Data = v
	return s
}

func (s *DeleteDimTableResponseBody) SetHttpStatusCode(v int32) *DeleteDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteDimTableResponseBody) SetMessage(v string) *DeleteDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteDimTableResponseBody) SetRequestId(v string) *DeleteDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDimTableResponseBody) SetSuccess(v bool) *DeleteDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteDimTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14156
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteDimTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteDimTableResponseBodyData) SetSubmissionId(v string) *DeleteDimTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
