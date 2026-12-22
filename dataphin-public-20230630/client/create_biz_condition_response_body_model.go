// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateBizConditionResponseBody
	GetCode() *string
	SetData(v *CreateBizConditionResponseBodyData) *CreateBizConditionResponseBody
	GetData() *CreateBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *CreateBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateBizConditionResponseBody
	GetSuccess() *bool
}

type CreateBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the basic business condition draft saved in this request.
	Data *CreateBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use Code and RequestId to locate the issue.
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

func (s CreateBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateBizConditionResponseBody) GetData() *CreateBizConditionResponseBodyData {
	return s.Data
}

func (s *CreateBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateBizConditionResponseBody) SetCode(v string) *CreateBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *CreateBizConditionResponseBody) SetData(v *CreateBizConditionResponseBodyData) *CreateBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *CreateBizConditionResponseBody) SetHttpStatusCode(v int32) *CreateBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateBizConditionResponseBody) SetMessage(v string) *CreateBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *CreateBizConditionResponseBody) SetRequestId(v string) *CreateBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateBizConditionResponseBody) SetSuccess(v bool) *CreateBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *CreateBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateBizConditionResponseBodyData struct {
	// The ID of the basic business condition. Pass this value to BizConditionId when calling SubmitBizCondition.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
}

func (s CreateBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateBizConditionResponseBodyData) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *CreateBizConditionResponseBodyData) SetBizConditionId(v int64) *CreateBizConditionResponseBodyData {
	s.BizConditionId = &v
	return s
}

func (s *CreateBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
