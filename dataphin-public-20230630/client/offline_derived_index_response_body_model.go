// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDerivedIndexResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineDerivedIndexResponseBody
	GetCode() *string
	SetData(v *OfflineDerivedIndexResponseBodyData) *OfflineDerivedIndexResponseBody
	GetData() *OfflineDerivedIndexResponseBodyData
	SetHttpStatusCode(v int32) *OfflineDerivedIndexResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineDerivedIndexResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineDerivedIndexResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineDerivedIndexResponseBody
	GetSuccess() *bool
}

type OfflineDerivedIndexResponseBody struct {
	// The request result code. If the request fails, check parameter, permission, or business validation errors in combination with Message.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *OfflineDerivedIndexResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of this request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request result description. For the failure reasons of each object in asynchronous operations, see Items[].ErrorMessage returned by GetModelAsyncResult.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of this request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must still query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineDerivedIndexResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineDerivedIndexResponseBody) GetData() *OfflineDerivedIndexResponseBodyData {
	return s.Data
}

func (s *OfflineDerivedIndexResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineDerivedIndexResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineDerivedIndexResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineDerivedIndexResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineDerivedIndexResponseBody) SetCode(v string) *OfflineDerivedIndexResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineDerivedIndexResponseBody) SetData(v *OfflineDerivedIndexResponseBodyData) *OfflineDerivedIndexResponseBody {
	s.Data = v
	return s
}

func (s *OfflineDerivedIndexResponseBody) SetHttpStatusCode(v int32) *OfflineDerivedIndexResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineDerivedIndexResponseBody) SetMessage(v string) *OfflineDerivedIndexResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineDerivedIndexResponseBody) SetRequestId(v string) *OfflineDerivedIndexResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineDerivedIndexResponseBody) SetSuccess(v bool) *OfflineDerivedIndexResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineDerivedIndexResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineDerivedIndexResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass them to GetModelAsyncResult along with the original ProjectId, tenant, and operation user.
	//
	// example:
	//
	// T_14137
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineDerivedIndexResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineDerivedIndexResponseBodyData) SetSubmissionId(v string) *OfflineDerivedIndexResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineDerivedIndexResponseBodyData) Validate() error {
	return dara.Validate(s)
}
