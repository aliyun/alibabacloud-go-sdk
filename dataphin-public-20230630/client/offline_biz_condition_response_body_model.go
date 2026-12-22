// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineBizConditionResponseBody
	GetCode() *string
	SetData(v *OfflineBizConditionResponseBodyData) *OfflineBizConditionResponseBody
	GetData() *OfflineBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *OfflineBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineBizConditionResponseBody
	GetSuccess() *bool
}

type OfflineBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *OfflineBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation is determined by Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. For asynchronous operations, see Items[].ErrorMessage returned by GetModelAsyncResult for the failure cause of each object.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must still query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineBizConditionResponseBody) GetData() *OfflineBizConditionResponseBodyData {
	return s.Data
}

func (s *OfflineBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineBizConditionResponseBody) SetCode(v string) *OfflineBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineBizConditionResponseBody) SetData(v *OfflineBizConditionResponseBodyData) *OfflineBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *OfflineBizConditionResponseBody) SetHttpStatusCode(v int32) *OfflineBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineBizConditionResponseBody) SetMessage(v string) *OfflineBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineBizConditionResponseBody) SetRequestId(v string) *OfflineBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineBizConditionResponseBody) SetSuccess(v bool) *OfflineBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineBizConditionResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and the subsequent characters intact, and pass the credential to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14146
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineBizConditionResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineBizConditionResponseBodyData) SetSubmissionId(v string) *OfflineBizConditionResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
