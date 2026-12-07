// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossRegionReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *CreateCrossRegionReplicationResponseBody
	GetData() *int64
	SetErrorCode(v string) *CreateCrossRegionReplicationResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CreateCrossRegionReplicationResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CreateCrossRegionReplicationResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CreateCrossRegionReplicationResponseBody
	GetRequestId() *string
}

type CreateCrossRegionReplicationResponseBody struct {
	// The ID of the cross-region replication task returned after the task is successfully created.
	//
	// example:
	//
	// 12345
	Data *int64 `json:"data,omitempty" xml:"data,omitempty"`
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

func (s CreateCrossRegionReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossRegionReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCrossRegionReplicationResponseBody) GetData() *int64 {
	return s.Data
}

func (s *CreateCrossRegionReplicationResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateCrossRegionReplicationResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CreateCrossRegionReplicationResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CreateCrossRegionReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCrossRegionReplicationResponseBody) SetData(v int64) *CreateCrossRegionReplicationResponseBody {
	s.Data = &v
	return s
}

func (s *CreateCrossRegionReplicationResponseBody) SetErrorCode(v string) *CreateCrossRegionReplicationResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateCrossRegionReplicationResponseBody) SetErrorMsg(v string) *CreateCrossRegionReplicationResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CreateCrossRegionReplicationResponseBody) SetHttpCode(v int32) *CreateCrossRegionReplicationResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CreateCrossRegionReplicationResponseBody) SetRequestId(v string) *CreateCrossRegionReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCrossRegionReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
