// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SubmitBizConditionResponseBody
	GetCode() *string
	SetData(v *SubmitBizConditionResponseBodyData) *SubmitBizConditionResponseBody
	GetData() *SubmitBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *SubmitBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SubmitBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *SubmitBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitBizConditionResponseBody
	GetSuccess() *bool
}

type SubmitBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check the Message parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save the SubmissionId and call the GetModelAsyncResult operation to query the final status.
	Data *SubmitBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s SubmitBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *SubmitBizConditionResponseBody) GetData() *SubmitBizConditionResponseBodyData {
	return s.Data
}

func (s *SubmitBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SubmitBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SubmitBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitBizConditionResponseBody) SetCode(v string) *SubmitBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *SubmitBizConditionResponseBody) SetData(v *SubmitBizConditionResponseBodyData) *SubmitBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *SubmitBizConditionResponseBody) SetHttpStatusCode(v int32) *SubmitBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SubmitBizConditionResponseBody) SetMessage(v string) *SubmitBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *SubmitBizConditionResponseBody) SetRequestId(v string) *SubmitBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitBizConditionResponseBody) SetSuccess(v bool) *SubmitBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitBizConditionResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and the subsequent characters intact, and pass it to the GetModelAsyncResult operation along with the original ProjectId, tenant ID, and operator ID.
	//
	// example:
	//
	// S_7357553118855936
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s SubmitBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitBizConditionResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *SubmitBizConditionResponseBodyData) SetSubmissionId(v string) *SubmitBizConditionResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *SubmitBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
