// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCrossRegionReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteCrossRegionReplicationResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteCrossRegionReplicationResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteCrossRegionReplicationResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteCrossRegionReplicationResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteCrossRegionReplicationResponseBody
	GetRequestId() *string
}

type DeleteCrossRegionReplicationResponseBody struct {
	// The value returned when the request succeeds. The value is success.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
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

func (s DeleteCrossRegionReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteCrossRegionReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteCrossRegionReplicationResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteCrossRegionReplicationResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteCrossRegionReplicationResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteCrossRegionReplicationResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteCrossRegionReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteCrossRegionReplicationResponseBody) SetData(v string) *DeleteCrossRegionReplicationResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponseBody) SetErrorCode(v string) *DeleteCrossRegionReplicationResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponseBody) SetErrorMsg(v string) *DeleteCrossRegionReplicationResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponseBody) SetHttpCode(v int32) *DeleteCrossRegionReplicationResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponseBody) SetRequestId(v string) *DeleteCrossRegionReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
