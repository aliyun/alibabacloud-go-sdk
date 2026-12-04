// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDisasterRecoveryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *CreateDisasterRecoveryResponseBody
	GetData() *int64
	SetErrorCode(v string) *CreateDisasterRecoveryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateDisasterRecoveryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateDisasterRecoveryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateDisasterRecoveryResponseBody
	GetRequestId() *string
}

type CreateDisasterRecoveryResponseBody struct {
	// The zone-disaster recovery configuration ID of the project returned after the creation succeeds. The data type is long.
	//
	// example:
	//
	// 12345
	Data *int64 `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails. For example, ILLEGAL_ARGUMENT is returned when the region of the project cannot be determined.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// region parameter is required for project disaster recovery
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request. The value is 200 if the creation succeeds.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can provide this value for troubleshooting.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateDisasterRecoveryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDisasterRecoveryResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDisasterRecoveryResponseBody) GetData() *int64 {
	return s.Data
}

func (s *CreateDisasterRecoveryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateDisasterRecoveryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateDisasterRecoveryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateDisasterRecoveryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDisasterRecoveryResponseBody) SetData(v int64) *CreateDisasterRecoveryResponseBody {
	s.Data = &v
	return s
}

func (s *CreateDisasterRecoveryResponseBody) SetErrorCode(v string) *CreateDisasterRecoveryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateDisasterRecoveryResponseBody) SetErrorMsg(v string) *CreateDisasterRecoveryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateDisasterRecoveryResponseBody) SetHttpCode(v int32) *CreateDisasterRecoveryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateDisasterRecoveryResponseBody) SetRequestId(v string) *CreateDisasterRecoveryResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDisasterRecoveryResponseBody) Validate() error {
	return dara.Validate(s)
}
