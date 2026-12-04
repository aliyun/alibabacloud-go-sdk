// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateComputePayAsYouGoQuotaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateComputePayAsYouGoQuotaResponseBody
	GetData() *string
	SetErrorCode(v string) *UpdateComputePayAsYouGoQuotaResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *UpdateComputePayAsYouGoQuotaResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *UpdateComputePayAsYouGoQuotaResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *UpdateComputePayAsYouGoQuotaResponseBody
	GetRequestId() *string
}

type UpdateComputePayAsYouGoQuotaResponseBody struct {
	// The result returned after the modification request is successfully processed.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// updateComputePayAsYouGoQuota param should not be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the error response. The example indicates a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot errors.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateComputePayAsYouGoQuotaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputePayAsYouGoQuotaResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) SetData(v string) *UpdateComputePayAsYouGoQuotaResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) SetErrorCode(v string) *UpdateComputePayAsYouGoQuotaResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) SetErrorMsg(v string) *UpdateComputePayAsYouGoQuotaResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) SetHttpCode(v int32) *UpdateComputePayAsYouGoQuotaResponseBody {
	s.HttpCode = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) SetRequestId(v string) *UpdateComputePayAsYouGoQuotaResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateComputePayAsYouGoQuotaResponseBody) Validate() error {
	return dara.Validate(s)
}
