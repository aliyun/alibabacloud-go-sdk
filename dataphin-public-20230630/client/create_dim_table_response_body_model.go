// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDimTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateDimTableResponseBody
	GetCode() *string
	SetData(v *CreateDimTableResponseBodyData) *CreateDimTableResponseBody
	GetData() *CreateDimTableResponseBodyData
	SetHttpStatusCode(v int32) *CreateDimTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateDimTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateDimTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateDimTableResponseBody
	GetSuccess() *bool
}

type CreateDimTableResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the saved dimension table draft.
	Data *CreateDimTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// The tracking ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateDimTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDimTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateDimTableResponseBody) GetData() *CreateDimTableResponseBodyData {
	return s.Data
}

func (s *CreateDimTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateDimTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateDimTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDimTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateDimTableResponseBody) SetCode(v string) *CreateDimTableResponseBody {
	s.Code = &v
	return s
}

func (s *CreateDimTableResponseBody) SetData(v *CreateDimTableResponseBodyData) *CreateDimTableResponseBody {
	s.Data = v
	return s
}

func (s *CreateDimTableResponseBody) SetHttpStatusCode(v int32) *CreateDimTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateDimTableResponseBody) SetMessage(v string) *CreateDimTableResponseBody {
	s.Message = &v
	return s
}

func (s *CreateDimTableResponseBody) SetRequestId(v string) *CreateDimTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDimTableResponseBody) SetSuccess(v bool) *CreateDimTableResponseBody {
	s.Success = &v
	return s
}

func (s *CreateDimTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDimTableResponseBodyData struct {
	// The dimension table ID. Pass this value to ModelId when calling SubmitDimTable.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s CreateDimTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateDimTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateDimTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateDimTableResponseBodyData) SetModelId(v int64) *CreateDimTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *CreateDimTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
