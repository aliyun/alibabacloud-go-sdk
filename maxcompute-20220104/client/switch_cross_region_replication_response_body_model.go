// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchCrossRegionReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *SwitchCrossRegionReplicationResponseBody
	GetData() *string
	SetErrorCode(v string) *SwitchCrossRegionReplicationResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *SwitchCrossRegionReplicationResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *SwitchCrossRegionReplicationResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *SwitchCrossRegionReplicationResponseBody
	GetRequestId() *string
}

type SwitchCrossRegionReplicationResponseBody struct {
	// The value ok returned when the request is processed successfully. This value is returned when the switchover is completed, the project has no replication tasks, or the tasks have already been switched.
	//
	// example:
	//
	// ok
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
	// The HTTP status code of the request. The value is 200 if the request succeeds.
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

func (s SwitchCrossRegionReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SwitchCrossRegionReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *SwitchCrossRegionReplicationResponseBody) GetData() *string {
	return s.Data
}

func (s *SwitchCrossRegionReplicationResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SwitchCrossRegionReplicationResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *SwitchCrossRegionReplicationResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *SwitchCrossRegionReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SwitchCrossRegionReplicationResponseBody) SetData(v string) *SwitchCrossRegionReplicationResponseBody {
	s.Data = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponseBody) SetErrorCode(v string) *SwitchCrossRegionReplicationResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponseBody) SetErrorMsg(v string) *SwitchCrossRegionReplicationResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponseBody) SetHttpCode(v int32) *SwitchCrossRegionReplicationResponseBody {
	s.HttpCode = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponseBody) SetRequestId(v string) *SwitchCrossRegionReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
