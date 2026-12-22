// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateAtomicIndexResponseBody
	GetCode() *string
	SetData(v *UpdateAtomicIndexResponseBodyData) *UpdateAtomicIndexResponseBody
	GetData() *UpdateAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *UpdateAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateAtomicIndexResponseBody
	GetSuccess() *bool
}

type UpdateAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the saved atomic metric draft.
	Data *UpdateAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation is determined by Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. If the request fails, check Code and RequestId together with this message to locate the issue.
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

func (s UpdateAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateAtomicIndexResponseBody) GetData() *UpdateAtomicIndexResponseBodyData {
	return s.Data
}

func (s *UpdateAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateAtomicIndexResponseBody) SetCode(v string) *UpdateAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateAtomicIndexResponseBody) SetData(v *UpdateAtomicIndexResponseBodyData) *UpdateAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *UpdateAtomicIndexResponseBody) SetHttpStatusCode(v int32) *UpdateAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateAtomicIndexResponseBody) SetMessage(v string) *UpdateAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateAtomicIndexResponseBody) SetRequestId(v string) *UpdateAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAtomicIndexResponseBody) SetSuccess(v bool) *UpdateAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAtomicIndexResponseBodyData struct {
	// The ID of the atomic metric. Pass this value to AtomicIndexId when calling SubmitAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
}

func (s UpdateAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexResponseBodyData) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateAtomicIndexResponseBodyData) SetAtomicIndexId(v int64) *UpdateAtomicIndexResponseBodyData {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
