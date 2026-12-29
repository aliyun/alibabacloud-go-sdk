// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateFactTableResponseBody
	GetCode() *string
	SetData(v *UpdateFactTableResponseBodyData) *UpdateFactTableResponseBody
	GetData() *UpdateFactTableResponseBodyData
	SetHttpStatusCode(v int32) *UpdateFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateFactTableResponseBody
	GetSuccess() *bool
}

type UpdateFactTableResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the fact table draft saved in this request.
	Data *UpdateFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check Code and RequestId to locate the issue.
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

func (s UpdateFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateFactTableResponseBody) GetData() *UpdateFactTableResponseBodyData {
	return s.Data
}

func (s *UpdateFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateFactTableResponseBody) SetCode(v string) *UpdateFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetData(v *UpdateFactTableResponseBodyData) *UpdateFactTableResponseBody {
	s.Data = v
	return s
}

func (s *UpdateFactTableResponseBody) SetHttpStatusCode(v int32) *UpdateFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetMessage(v string) *UpdateFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetRequestId(v string) *UpdateFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateFactTableResponseBody) SetSuccess(v bool) *UpdateFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateFactTableResponseBodyData struct {
	// The ID of the fact table. Pass this value to ModelId when you call SubmitFactTable.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s UpdateFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateFactTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateFactTableResponseBodyData) SetModelId(v int64) *UpdateFactTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *UpdateFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
