// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDerivedAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateDerivedAtomicIndexResponseBody
	GetCode() *string
	SetData(v *CreateDerivedAtomicIndexResponseBodyData) *CreateDerivedAtomicIndexResponseBody
	GetData() *CreateDerivedAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *CreateDerivedAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateDerivedAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateDerivedAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateDerivedAtomicIndexResponseBody
	GetSuccess() *bool
}

type CreateDerivedAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the draft derived atomic metric saved in this request.
	Data *CreateDerivedAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on the Success field and the specific operation result.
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

func (s CreateDerivedAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateDerivedAtomicIndexResponseBody) GetData() *CreateDerivedAtomicIndexResponseBodyData {
	return s.Data
}

func (s *CreateDerivedAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateDerivedAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateDerivedAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDerivedAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateDerivedAtomicIndexResponseBody) SetCode(v string) *CreateDerivedAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) SetData(v *CreateDerivedAtomicIndexResponseBodyData) *CreateDerivedAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) SetHttpStatusCode(v int32) *CreateDerivedAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) SetMessage(v string) *CreateDerivedAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) SetRequestId(v string) *CreateDerivedAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) SetSuccess(v bool) *CreateDerivedAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDerivedAtomicIndexResponseBodyData struct {
	// The ID of the derived atomic metric. Pass this value to AtomicIndexId when calling SubmitAtomicIndex.
	//
	// example:
	//
	// 223538
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
}

func (s CreateDerivedAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexResponseBodyData) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *CreateDerivedAtomicIndexResponseBodyData) SetAtomicIndexId(v int64) *CreateDerivedAtomicIndexResponseBodyData {
	s.AtomicIndexId = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
