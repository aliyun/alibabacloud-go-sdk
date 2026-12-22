// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteDerivedIndexResponseBody
	GetCode() *string
	SetData(v *DeleteDerivedIndexResponseBodyData) *DeleteDerivedIndexResponseBody
	GetData() *DeleteDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *DeleteDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteDerivedIndexResponseBody
	GetSuccess() *bool
}

type DeleteDerivedIndexResponseBody struct {
	// The request result code. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request result description. For the failure reasons of each object in asynchronous operations, see Items[].ErrorMessage returned by GetModelAsyncResult.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the current request. Provide this value when troubleshooting API errors. It cannot be used as a model ID or asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the current request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteDerivedIndexResponseBody) GetData() *DeleteDerivedIndexResponseBodyData {
	return s.Data
}

func (s *DeleteDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteDerivedIndexResponseBody) SetCode(v string) *DeleteDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteDerivedIndexResponseBody) SetData(v *DeleteDerivedIndexResponseBodyData) *DeleteDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *DeleteDerivedIndexResponseBody) SetHttpStatusCode(v int32) *DeleteDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteDerivedIndexResponseBody) SetMessage(v string) *DeleteDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteDerivedIndexResponseBody) SetRequestId(v string) *DeleteDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDerivedIndexResponseBody) SetSuccess(v bool) *DeleteDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteDerivedIndexResponseBodyData struct {
	// The asynchronous query credential for the current operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass them to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14138
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteDerivedIndexResponseBodyData) SetSubmissionId(v string) *DeleteDerivedIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteDerivedIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
