// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCompositeBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateCompositeBizConditionResponseBody
	GetCode() *string
	SetData(v *UpdateCompositeBizConditionResponseBodyData) *UpdateCompositeBizConditionResponseBody
	GetData() *UpdateCompositeBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *UpdateCompositeBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateCompositeBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateCompositeBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateCompositeBizConditionResponseBody
	GetSuccess() *bool
}

type UpdateCompositeBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the composite business condition draft saved in this request.
	Data *UpdateCompositeBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation is determined by Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check Code and RequestId together with this message to locate the issue.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateCompositeBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateCompositeBizConditionResponseBody) GetData() *UpdateCompositeBizConditionResponseBodyData {
	return s.Data
}

func (s *UpdateCompositeBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateCompositeBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateCompositeBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateCompositeBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateCompositeBizConditionResponseBody) SetCode(v string) *UpdateCompositeBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) SetData(v *UpdateCompositeBizConditionResponseBodyData) *UpdateCompositeBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) SetHttpStatusCode(v int32) *UpdateCompositeBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) SetMessage(v string) *UpdateCompositeBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) SetRequestId(v string) *UpdateCompositeBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) SetSuccess(v bool) *UpdateCompositeBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCompositeBizConditionResponseBodyData struct {
	// The ID of the composite business condition. Pass this ID to BizConditionId when calling SubmitBizCondition.
	//
	// example:
	//
	// 223544
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
}

func (s UpdateCompositeBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateCompositeBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateCompositeBizConditionResponseBodyData) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateCompositeBizConditionResponseBodyData) SetBizConditionId(v int64) *UpdateCompositeBizConditionResponseBodyData {
	s.BizConditionId = &v
	return s
}

func (s *UpdateCompositeBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
