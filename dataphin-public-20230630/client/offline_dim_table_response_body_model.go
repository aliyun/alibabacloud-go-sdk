// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineDimTableResponseBody
	GetCode() *string
	SetData(v *OfflineDimTableResponseBodyData) *OfflineDimTableResponseBody
	GetData() *OfflineDimTableResponseBodyData
	SetHttpStatusCode(v int32) *OfflineDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineDimTableResponseBody
	GetSuccess() *bool
}

type OfflineDimTableResponseBody struct {
	// The result code of the request. If the request fails, check the Message parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call the GetModelAsyncResult operation to query the final status.
	Data *OfflineDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on the Success parameter and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. For asynchronous operations, refer to the Items[].ErrorMessage parameter returned by the GetModelAsyncResult operation for the failure cause of each object.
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
	// Indicates whether the request is successful. If the value is false, check the Code and Message parameters. For asynchronous operations, you must query the final status after the request is accepted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineDimTableResponseBody) GetData() *OfflineDimTableResponseBodyData {
	return s.Data
}

func (s *OfflineDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineDimTableResponseBody) SetCode(v string) *OfflineDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineDimTableResponseBody) SetData(v *OfflineDimTableResponseBodyData) *OfflineDimTableResponseBody {
	s.Data = v
	return s
}

func (s *OfflineDimTableResponseBody) SetHttpStatusCode(v int32) *OfflineDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineDimTableResponseBody) SetMessage(v string) *OfflineDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineDimTableResponseBody) SetRequestId(v string) *OfflineDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineDimTableResponseBody) SetSuccess(v bool) *OfflineDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineDimTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass them to the GetModelAsyncResult operation along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14153
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineDimTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineDimTableResponseBodyData) SetSubmissionId(v string) *OfflineDimTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
