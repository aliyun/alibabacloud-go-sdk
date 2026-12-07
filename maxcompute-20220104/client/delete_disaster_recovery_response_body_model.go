// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDisasterRecoveryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteDisasterRecoveryResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteDisasterRecoveryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteDisasterRecoveryResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteDisasterRecoveryResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteDisasterRecoveryResponseBody
	GetRequestId() *string
}

type DeleteDisasterRecoveryResponseBody struct {
	// The returned data. The value is success if the request is processed successfully. This value is also returned if the project passes the tenant ownership check but has no disaster recovery configuration.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails. For example, if you request to disable disaster recovery while it is being initialized, ILLEGAL_REQUEST is returned.
	//
	// example:
	//
	// ILLEGAL_REQUEST
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Can\"t delete project disaster recovery when it is initialing
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request. The value is 200 if the request is successful, or 400 if disaster recovery is being initialized.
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

func (s DeleteDisasterRecoveryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDisasterRecoveryResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDisasterRecoveryResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteDisasterRecoveryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteDisasterRecoveryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteDisasterRecoveryResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteDisasterRecoveryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDisasterRecoveryResponseBody) SetData(v string) *DeleteDisasterRecoveryResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteDisasterRecoveryResponseBody) SetErrorCode(v string) *DeleteDisasterRecoveryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteDisasterRecoveryResponseBody) SetErrorMsg(v string) *DeleteDisasterRecoveryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteDisasterRecoveryResponseBody) SetHttpCode(v int32) *DeleteDisasterRecoveryResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteDisasterRecoveryResponseBody) SetRequestId(v string) *DeleteDisasterRecoveryResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDisasterRecoveryResponseBody) Validate() error {
	return dara.Validate(s)
}
