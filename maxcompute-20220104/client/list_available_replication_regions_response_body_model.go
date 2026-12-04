// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableReplicationRegionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListAvailableReplicationRegionsResponseBody
	GetData() []*string
	SetErrorCode(v string) *ListAvailableReplicationRegionsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAvailableReplicationRegionsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAvailableReplicationRegionsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAvailableReplicationRegionsResponseBody
	GetRequestId() *string
}

type ListAvailableReplicationRegionsResponseBody struct {
	// The list of region IDs that can serve as destinations for cross-region replication. The list does not include the region where the source project is located. If no destination regions are available, an empty list is returned.
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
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
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAvailableReplicationRegionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableReplicationRegionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAvailableReplicationRegionsResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListAvailableReplicationRegionsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAvailableReplicationRegionsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAvailableReplicationRegionsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAvailableReplicationRegionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAvailableReplicationRegionsResponseBody) SetData(v []*string) *ListAvailableReplicationRegionsResponseBody {
	s.Data = v
	return s
}

func (s *ListAvailableReplicationRegionsResponseBody) SetErrorCode(v string) *ListAvailableReplicationRegionsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAvailableReplicationRegionsResponseBody) SetErrorMsg(v string) *ListAvailableReplicationRegionsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAvailableReplicationRegionsResponseBody) SetHttpCode(v int32) *ListAvailableReplicationRegionsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAvailableReplicationRegionsResponseBody) SetRequestId(v string) *ListAvailableReplicationRegionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAvailableReplicationRegionsResponseBody) Validate() error {
	return dara.Validate(s)
}
