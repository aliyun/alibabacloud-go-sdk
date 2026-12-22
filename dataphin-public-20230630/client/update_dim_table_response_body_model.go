// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateDimTableResponseBody
	GetCode() *string
	SetData(v *UpdateDimTableResponseBodyData) *UpdateDimTableResponseBody
	GetData() *UpdateDimTableResponseBodyData
	SetHttpStatusCode(v int32) *UpdateDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateDimTableResponseBody
	GetSuccess() *bool
}

type UpdateDimTableResponseBody struct {
	// The result code of the request. If the request fails, use this code together with Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the dimension table draft saved in this request.
	Data *UpdateDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on the Success field and the specific operation result.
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
	// The trace ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateDimTableResponseBody) GetData() *UpdateDimTableResponseBodyData {
	return s.Data
}

func (s *UpdateDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateDimTableResponseBody) SetCode(v string) *UpdateDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateDimTableResponseBody) SetData(v *UpdateDimTableResponseBodyData) *UpdateDimTableResponseBody {
	s.Data = v
	return s
}

func (s *UpdateDimTableResponseBody) SetHttpStatusCode(v int32) *UpdateDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateDimTableResponseBody) SetMessage(v string) *UpdateDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateDimTableResponseBody) SetRequestId(v string) *UpdateDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDimTableResponseBody) SetSuccess(v bool) *UpdateDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDimTableResponseBodyData struct {
	// The ID of the dimension table. Pass this value to ModelId when you call SubmitDimTable.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s UpdateDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateDimTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateDimTableResponseBodyData) SetModelId(v int64) *UpdateDimTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
