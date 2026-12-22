// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedAtomicIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateDerivedAtomicIndexResponseBody
	GetCode() *string
	SetData(v *UpdateDerivedAtomicIndexResponseBodyData) *UpdateDerivedAtomicIndexResponseBody
	GetData() *UpdateDerivedAtomicIndexResponseBodyData
	SetHttpStatusCode(v int32) *UpdateDerivedAtomicIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateDerivedAtomicIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateDerivedAtomicIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateDerivedAtomicIndexResponseBody
	GetSuccess() *bool
}

type UpdateDerivedAtomicIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the derived atomic metric draft saved in this request.
	Data *UpdateDerivedAtomicIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. Business success is determined by Success and the specific operation result.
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
	// The tracking ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If false, check Code and Message. If true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateDerivedAtomicIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetData() *UpdateDerivedAtomicIndexResponseBodyData {
	return s.Data
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDerivedAtomicIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetCode(v string) *UpdateDerivedAtomicIndexResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetData(v *UpdateDerivedAtomicIndexResponseBodyData) *UpdateDerivedAtomicIndexResponseBody {
	s.Data = v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetHttpStatusCode(v int32) *UpdateDerivedAtomicIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetMessage(v string) *UpdateDerivedAtomicIndexResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetRequestId(v string) *UpdateDerivedAtomicIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) SetSuccess(v bool) *UpdateDerivedAtomicIndexResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDerivedAtomicIndexResponseBodyData struct {
	// The ID of the derived atomic metric. Pass it to AtomicIndexId when calling SubmitAtomicIndex.
	//
	// example:
	//
	// 223538
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
}

func (s UpdateDerivedAtomicIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexResponseBodyData) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *UpdateDerivedAtomicIndexResponseBodyData) SetAtomicIndexId(v int64) *UpdateDerivedAtomicIndexResponseBodyData {
	s.AtomicIndexId = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
