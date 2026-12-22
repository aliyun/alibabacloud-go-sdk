// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEnumDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateEnumDimTableResponseBody
	GetCode() *string
	SetData(v *UpdateEnumDimTableResponseBodyData) *UpdateEnumDimTableResponseBody
	GetData() *UpdateEnumDimTableResponseBodyData
	SetHttpStatusCode(v int32) *UpdateEnumDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateEnumDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateEnumDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateEnumDimTableResponseBody
	GetSuccess() *bool
}

type UpdateEnumDimTableResponseBody struct {
	// The result code of the request. If the request fails, use this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the enumeration dimension table draft saved in the current request.
	Data *UpdateEnumDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the current request. The success of the business operation is determined by Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use this message together with Code and RequestId to locate the issue.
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
	// Indicates whether the current request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateEnumDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateEnumDimTableResponseBody) GetData() *UpdateEnumDimTableResponseBodyData {
	return s.Data
}

func (s *UpdateEnumDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateEnumDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateEnumDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateEnumDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateEnumDimTableResponseBody) SetCode(v string) *UpdateEnumDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateEnumDimTableResponseBody) SetData(v *UpdateEnumDimTableResponseBodyData) *UpdateEnumDimTableResponseBody {
	s.Data = v
	return s
}

func (s *UpdateEnumDimTableResponseBody) SetHttpStatusCode(v int32) *UpdateEnumDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateEnumDimTableResponseBody) SetMessage(v string) *UpdateEnumDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateEnumDimTableResponseBody) SetRequestId(v string) *UpdateEnumDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateEnumDimTableResponseBody) SetSuccess(v bool) *UpdateEnumDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateEnumDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateEnumDimTableResponseBodyData struct {
	// The ID of the enumeration dimension table. Pass this value to ModelId when calling SubmitDimTable.
	//
	// example:
	//
	// 223501
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s UpdateEnumDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateEnumDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateEnumDimTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateEnumDimTableResponseBodyData) SetModelId(v int64) *UpdateEnumDimTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateEnumDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
