// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateFactTableResponseBody
	GetCode() *string
	SetData(v *CreateFactTableResponseBodyData) *CreateFactTableResponseBody
	GetData() *CreateFactTableResponseBodyData
	SetHttpStatusCode(v int32) *CreateFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateFactTableResponseBody
	GetSuccess() *bool
}

type CreateFactTableResponseBody struct {
	// The result code of the request. If the request fails, use this code together with the Message parameter to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the saved fact table draft.
	Data *CreateFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success parameter and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use this message together with the Code and RequestId parameters to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The trace ID of the request. Provide this value when you troubleshoot API errors. Do not use this value as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check the Code and Message parameters. If the value is true, read the Data parameter.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *CreateFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateFactTableResponseBody) GetData() *CreateFactTableResponseBodyData {
	return s.Data
}

func (s *CreateFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateFactTableResponseBody) SetCode(v string) *CreateFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *CreateFactTableResponseBody) SetData(v *CreateFactTableResponseBodyData) *CreateFactTableResponseBody {
	s.Data = v
	return s
}

func (s *CreateFactTableResponseBody) SetHttpStatusCode(v int32) *CreateFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateFactTableResponseBody) SetMessage(v string) *CreateFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *CreateFactTableResponseBody) SetRequestId(v string) *CreateFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateFactTableResponseBody) SetSuccess(v bool) *CreateFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *CreateFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateFactTableResponseBodyData struct {
	// The ID of the fact table. Pass this value to the ModelId parameter when you call SubmitFactTable.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
}

func (s CreateFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateFactTableResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateFactTableResponseBodyData) SetModelId(v int64) *CreateFactTableResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *CreateFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
