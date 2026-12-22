// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineAtomicIndexResponseBody
	GetCode() *string
	SetData(v *OfflineAtomicIndexResponseBodyData) *OfflineAtomicIndexResponseBody
	GetData() *OfflineAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *OfflineAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineAtomicIndexResponseBody
	GetSuccess() *bool
}

type OfflineAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *OfflineAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. For asynchronous operations, you must query the final status after the request is accepted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineAtomicIndexResponseBody) GetData() *OfflineAtomicIndexResponseBodyData {
	return s.Data
}

func (s *OfflineAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineAtomicIndexResponseBody) SetCode(v string) *OfflineAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineAtomicIndexResponseBody) SetData(v *OfflineAtomicIndexResponseBodyData) *OfflineAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *OfflineAtomicIndexResponseBody) SetHttpStatusCode(v int32) *OfflineAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineAtomicIndexResponseBody) SetMessage(v string) *OfflineAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineAtomicIndexResponseBody) SetRequestId(v string) *OfflineAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineAtomicIndexResponseBody) SetSuccess(v bool) *OfflineAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineAtomicIndexResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14145
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineAtomicIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineAtomicIndexResponseBodyData) SetSubmissionId(v string) *OfflineAtomicIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
