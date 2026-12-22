// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineSummaryTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineSummaryTableResponseBody
	GetCode() *string
	SetData(v *OfflineSummaryTableResponseBodyData) *OfflineSummaryTableResponseBody
	GetData() *OfflineSummaryTableResponseBodyData
	SetHttpStatusCode(v int32) *OfflineSummaryTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineSummaryTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineSummaryTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineSummaryTableResponseBody
	GetSuccess() *bool
}

type OfflineSummaryTableResponseBody struct {
	// The request result code. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *OfflineSummaryTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of this request. The business success depends on Success and the specific operation result.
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
	// The tracking ID of this request. Provide this value when troubleshooting API errors. Do not use it as a model ID or asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must still query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineSummaryTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineSummaryTableResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineSummaryTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineSummaryTableResponseBody) GetData() *OfflineSummaryTableResponseBodyData {
	return s.Data
}

func (s *OfflineSummaryTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineSummaryTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineSummaryTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineSummaryTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineSummaryTableResponseBody) SetCode(v string) *OfflineSummaryTableResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineSummaryTableResponseBody) SetData(v *OfflineSummaryTableResponseBodyData) *OfflineSummaryTableResponseBody {
	s.Data = v
	return s
}

func (s *OfflineSummaryTableResponseBody) SetHttpStatusCode(v int32) *OfflineSummaryTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineSummaryTableResponseBody) SetMessage(v string) *OfflineSummaryTableResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineSummaryTableResponseBody) SetRequestId(v string) *OfflineSummaryTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineSummaryTableResponseBody) SetSuccess(v bool) *OfflineSummaryTableResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineSummaryTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineSummaryTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14139
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineSummaryTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineSummaryTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineSummaryTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineSummaryTableResponseBodyData) SetSubmissionId(v string) *OfflineSummaryTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineSummaryTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
