// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCompositeBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateCompositeBizConditionResponseBody
	GetCode() *string
	SetData(v *CreateCompositeBizConditionResponseBodyData) *CreateCompositeBizConditionResponseBody
	GetData() *CreateCompositeBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *CreateCompositeBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateCompositeBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateCompositeBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCompositeBizConditionResponseBody
	GetSuccess() *bool
}

type CreateCompositeBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check this parameter together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the composite business condition draft saved in this request.
	Data *CreateCompositeBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success parameter and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check this parameter together with Code and RequestId to locate the issue.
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

func (s CreateCompositeBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateCompositeBizConditionResponseBody) GetData() *CreateCompositeBizConditionResponseBodyData {
	return s.Data
}

func (s *CreateCompositeBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateCompositeBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateCompositeBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCompositeBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCompositeBizConditionResponseBody) SetCode(v string) *CreateCompositeBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) SetData(v *CreateCompositeBizConditionResponseBodyData) *CreateCompositeBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) SetHttpStatusCode(v int32) *CreateCompositeBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) SetMessage(v string) *CreateCompositeBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) SetRequestId(v string) *CreateCompositeBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) SetSuccess(v bool) *CreateCompositeBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateCompositeBizConditionResponseBodyData struct {
	// The ID of the composite business condition. Pass this value to BizConditionId when calling SubmitBizCondition.
	//
	// example:
	//
	// 223544
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
}

func (s CreateCompositeBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateCompositeBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateCompositeBizConditionResponseBodyData) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *CreateCompositeBizConditionResponseBodyData) SetBizConditionId(v int64) *CreateCompositeBizConditionResponseBodyData {
	s.BizConditionId = &v
	return s
}

func (s *CreateCompositeBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
