// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateDerivedIndexResponseBody
	GetCode() *string
	SetData(v *UpdateDerivedIndexResponseBodyData) *UpdateDerivedIndexResponseBody
	GetData() *UpdateDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *UpdateDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateDerivedIndexResponseBody
	GetSuccess() *bool
}

type UpdateDerivedIndexResponseBody struct {
	// The result code of the request. If the request fails, check Message along with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The identifier of the derived metric draft saved in this request.
	Data *UpdateDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The success of the business operation depends on the Success field and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, use this message along with Code and RequestId to locate the issue.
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

func (s UpdateDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateDerivedIndexResponseBody) GetData() *UpdateDerivedIndexResponseBodyData {
	return s.Data
}

func (s *UpdateDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateDerivedIndexResponseBody) SetCode(v string) *UpdateDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateDerivedIndexResponseBody) SetData(v *UpdateDerivedIndexResponseBodyData) *UpdateDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *UpdateDerivedIndexResponseBody) SetHttpStatusCode(v int32) *UpdateDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateDerivedIndexResponseBody) SetMessage(v string) *UpdateDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateDerivedIndexResponseBody) SetRequestId(v string) *UpdateDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDerivedIndexResponseBody) SetSuccess(v bool) *UpdateDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDerivedIndexResponseBodyData struct {
	// The ID of the derived metric. Add this ID to the DerivedIndexIdList array when calling SubmitDerivedIndex.
	//
	// example:
	//
	// 223556
	DerivedIndexId *int64 `json:"DerivedIndexId,omitempty" xml:"DerivedIndexId,omitempty"`
}

func (s UpdateDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexResponseBodyData) GetDerivedIndexId() *int64 {
	return s.DerivedIndexId
}

func (s *UpdateDerivedIndexResponseBodyData) SetDerivedIndexId(v int64) *UpdateDerivedIndexResponseBodyData {
	s.DerivedIndexId = &v
	return s
}

func (s *UpdateDerivedIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
