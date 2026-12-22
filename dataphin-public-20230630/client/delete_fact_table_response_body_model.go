// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteFactTableResponseBody
	GetCode() *string
	SetData(v *DeleteFactTableResponseBodyData) *DeleteFactTableResponseBody
	GetData() *DeleteFactTableResponseBodyData
	SetHttpStatusCode(v int32) *DeleteFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteFactTableResponseBody
	GetSuccess() *bool
}

type DeleteFactTableResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this field to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The description of the request result. For asynchronous operations, refer to the Items[].ErrorMessage returned by GetModelAsyncResult for the failure cause of each object.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. For asynchronous operations, you must also query the final status after the request is accepted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteFactTableResponseBody) GetData() *DeleteFactTableResponseBodyData {
	return s.Data
}

func (s *DeleteFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteFactTableResponseBody) SetCode(v string) *DeleteFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteFactTableResponseBody) SetData(v *DeleteFactTableResponseBodyData) *DeleteFactTableResponseBody {
	s.Data = v
	return s
}

func (s *DeleteFactTableResponseBody) SetHttpStatusCode(v int32) *DeleteFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteFactTableResponseBody) SetMessage(v string) *DeleteFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteFactTableResponseBody) SetRequestId(v string) *DeleteFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteFactTableResponseBody) SetSuccess(v bool) *DeleteFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteFactTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14152
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteFactTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteFactTableResponseBodyData) SetSubmissionId(v string) *DeleteFactTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
