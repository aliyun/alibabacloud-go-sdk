// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateBizConditionResponseBody
	GetCode() *string
	SetData(v *UpdateBizConditionResponseBodyData) *UpdateBizConditionResponseBody
	GetData() *UpdateBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *UpdateBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateBizConditionResponseBody
	GetSuccess() *bool
}

type UpdateBizConditionResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the basic business condition draft saved in this request.
	Data *UpdateBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on the Success parameter and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check Code and RequestId together with this parameter to locate the issue.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateBizConditionResponseBody) GetData() *UpdateBizConditionResponseBodyData {
	return s.Data
}

func (s *UpdateBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateBizConditionResponseBody) SetCode(v string) *UpdateBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateBizConditionResponseBody) SetData(v *UpdateBizConditionResponseBodyData) *UpdateBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *UpdateBizConditionResponseBody) SetHttpStatusCode(v int32) *UpdateBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateBizConditionResponseBody) SetMessage(v string) *UpdateBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateBizConditionResponseBody) SetRequestId(v string) *UpdateBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateBizConditionResponseBody) SetSuccess(v bool) *UpdateBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateBizConditionResponseBodyData struct {
	// The ID of the basic business condition. Pass this value to BizConditionId when you call SubmitBizCondition.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
}

func (s UpdateBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateBizConditionResponseBodyData) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *UpdateBizConditionResponseBodyData) SetBizConditionId(v int64) *UpdateBizConditionResponseBodyData {
	s.BizConditionId = &v
	return s
}

func (s *UpdateBizConditionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
