// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteBizConditionResponseBody
	GetCode() *string
	SetData(v *DeleteBizConditionResponseBodyData) *DeleteBizConditionResponseBody
	GetData() *DeleteBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *DeleteBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteBizConditionResponseBody
	GetSuccess() *bool
}

type DeleteBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *DeleteBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. For asynchronous operations, refer to Items[].ErrorMessage returned by GetModelAsyncResult for the failure reasons of each object.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of the current request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the current request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must still query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteBizConditionResponseBody) GetData() *DeleteBizConditionResponseBodyData {
	return s.Data
}

func (s *DeleteBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteBizConditionResponseBody) SetCode(v string) *DeleteBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteBizConditionResponseBody) SetData(v *DeleteBizConditionResponseBodyData) *DeleteBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *DeleteBizConditionResponseBody) SetHttpStatusCode(v int32) *DeleteBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteBizConditionResponseBody) SetMessage(v string) *DeleteBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteBizConditionResponseBody) SetRequestId(v string) *DeleteBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteBizConditionResponseBody) SetSuccess(v bool) *DeleteBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteBizConditionResponseBodyData struct {
	// The asynchronous query credential for the current operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass it to GetModelAsyncResult along with the original ProjectId, tenant, and operating user.
	//
	// example:
	//
	// T_14149
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s DeleteBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteBizConditionResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *DeleteBizConditionResponseBodyData) SetSubmissionId(v string) *DeleteBizConditionResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *DeleteBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
