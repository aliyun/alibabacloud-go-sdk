// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineFactTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *OfflineFactTableResponseBody
	GetCode() *string
	SetData(v *OfflineFactTableResponseBodyData) *OfflineFactTableResponseBody
	GetData() *OfflineFactTableResponseBodyData
	SetHttpStatusCode(v int32) *OfflineFactTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *OfflineFactTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *OfflineFactTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *OfflineFactTableResponseBody
	GetSuccess() *bool
}

type OfflineFactTableResponseBody struct {
	// The result code of the request. If the request fails, check Message to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The acceptance result. Save SubmissionId and call GetModelAsyncResult to query the final status.
	Data *OfflineFactTableResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. Business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result description of the request. For the failure reasons of each object in asynchronous operations, see Items[].ErrorMessage returned by GetModelAsyncResult.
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
	// Indicates whether the request is successful. If the value is false, check Code and Message. After an asynchronous operation is accepted, you must query the final status.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s OfflineFactTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableResponseBody) GoString() string {
	return s.String()
}

func (s *OfflineFactTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *OfflineFactTableResponseBody) GetData() *OfflineFactTableResponseBodyData {
	return s.Data
}

func (s *OfflineFactTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *OfflineFactTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *OfflineFactTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OfflineFactTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *OfflineFactTableResponseBody) SetCode(v string) *OfflineFactTableResponseBody {
	s.Code = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetData(v *OfflineFactTableResponseBodyData) *OfflineFactTableResponseBody {
	s.Data = v
	return s
}

func (s *OfflineFactTableResponseBody) SetHttpStatusCode(v int32) *OfflineFactTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetMessage(v string) *OfflineFactTableResponseBody {
	s.Message = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetRequestId(v string) *OfflineFactTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *OfflineFactTableResponseBody) SetSuccess(v bool) *OfflineFactTableResponseBody {
	s.Success = &v
	return s
}

func (s *OfflineFactTableResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineFactTableResponseBodyData struct {
	// The asynchronous query credential for this operation. Keep the S_ or T_ prefix and subsequent characters intact, and pass them to GetModelAsyncResult along with the original ProjectId, tenant, and operation user.
	//
	// example:
	//
	// T_14151
	SubmissionId *string `json:"SubmissionId,omitempty" xml:"SubmissionId,omitempty"`
}

func (s OfflineFactTableResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableResponseBodyData) GoString() string {
	return s.String()
}

func (s *OfflineFactTableResponseBodyData) GetSubmissionId() *string {
	return s.SubmissionId
}

func (s *OfflineFactTableResponseBodyData) SetSubmissionId(v string) *OfflineFactTableResponseBodyData {
	s.SubmissionId = &v
	return s
}

func (s *OfflineFactTableResponseBodyData) Validate() error {
	return dara.Validate(s)
}
