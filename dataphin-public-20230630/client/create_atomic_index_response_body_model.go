// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAtomicIndexResponseBody
	GetCode() *string
	SetData(v *CreateAtomicIndexResponseBodyData) *CreateAtomicIndexResponseBody
	GetData() *CreateAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *CreateAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAtomicIndexResponseBody
	GetSuccess() *bool
}

type CreateAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the saved atomic metric draft.
	Data *CreateAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on Success and the specific operation result.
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

func (s CreateAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAtomicIndexResponseBody) GetData() *CreateAtomicIndexResponseBodyData {
	return s.Data
}

func (s *CreateAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAtomicIndexResponseBody) SetCode(v string) *CreateAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetData(v *CreateAtomicIndexResponseBodyData) *CreateAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetHttpStatusCode(v int32) *CreateAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetMessage(v string) *CreateAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetRequestId(v string) *CreateAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) SetSuccess(v bool) *CreateAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAtomicIndexResponseBodyData struct {
	// The atomic metric ID. Pass it to AtomicIndexId when calling SubmitAtomicIndex.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
}

func (s CreateAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexResponseBodyData) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *CreateAtomicIndexResponseBodyData) SetAtomicIndexId(v int64) *CreateAtomicIndexResponseBodyData {
	s.AtomicIndexId = &v
	return s
}

func (s *CreateAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
