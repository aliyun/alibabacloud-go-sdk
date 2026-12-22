// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSummaryTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteSummaryTableResponseBody
	GetCode() *string
	SetData(v *DeleteSummaryTableResponseBodyData) *DeleteSummaryTableResponseBody
	GetData() *DeleteSummaryTableResponseBodyData
	SetHttpStatusCode(v int32) *DeleteSummaryTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteSummaryTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteSummaryTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteSummaryTableResponseBody
	GetSuccess() *bool
}

type DeleteSummaryTableResponseBody struct {
	// The request result code. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteSummaryTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. Business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request result description. For asynchronous operations, see Items[].ErrorMessage returned by GetModelAsyncResult for the failure cause of each object.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. For asynchronous operations, you must query the final status after the request is accepted.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteSummaryTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSummaryTableResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSummaryTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteSummaryTableResponseBody) GetData() *DeleteSummaryTableResponseBodyData {
	return s.Data
}

func (s *DeleteSummaryTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteSummaryTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteSummaryTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSummaryTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteSummaryTableResponseBody) SetCode(v string) *DeleteSummaryTableResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteSummaryTableResponseBody) SetData(v *DeleteSummaryTableResponseBodyData) *DeleteSummaryTableResponseBody {
	s.Data = v
	return s
}

func (s *DeleteSummaryTableResponseBody) SetHttpStatusCode(v int32) *DeleteSummaryTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteSummaryTableResponseBody) SetMessage(v string) *DeleteSummaryTableResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteSummaryTableResponseBody) SetRequestId(v string) *DeleteSummaryTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSummaryTableResponseBody) SetSuccess(v bool) *DeleteSummaryTableResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteSummaryTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteSummaryTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass them to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14140
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteSummaryTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteSummaryTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteSummaryTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteSummaryTableResponseBodyData) SetSubmissionId(v string) *DeleteSummaryTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteSummaryTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
