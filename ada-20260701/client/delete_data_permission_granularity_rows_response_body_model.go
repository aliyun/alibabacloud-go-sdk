// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataPermissionGranularityRowsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeletedCount(v int32) *DeleteDataPermissionGranularityRowsResponseBody
	GetDeletedCount() *int32
	SetGranularityId(v string) *DeleteDataPermissionGranularityRowsResponseBody
	GetGranularityId() *string
	SetRequestId(v string) *DeleteDataPermissionGranularityRowsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteDataPermissionGranularityRowsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DeleteDataPermissionGranularityRowsResponseBody
	GetTotalCount() *int32
}

type DeleteDataPermissionGranularityRowsResponseBody struct {
	// The actual number of authorization rows deleted from the managed authorization table in this request.
	//
	// example:
	//
	// 2
	DeletedCount *int32 `json:"DeletedCount,omitempty" xml:"DeletedCount,omitempty"`
	// The unique identifier of the permission granularity corresponding to this deletion.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The unique identifier of the request, which is used to associate the request with server logs.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success. If the request fails, an error response is returned.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of remaining authorization rows in the managed authorization table after this deletion.
	//
	// example:
	//
	// 23
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DeleteDataPermissionGranularityRowsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataPermissionGranularityRowsResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) GetDeletedCount() *int32 {
	return s.DeletedCount
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) GetGranularityId() *string {
	return s.GranularityId
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) SetDeletedCount(v int32) *DeleteDataPermissionGranularityRowsResponseBody {
	s.DeletedCount = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) SetGranularityId(v string) *DeleteDataPermissionGranularityRowsResponseBody {
	s.GranularityId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) SetRequestId(v string) *DeleteDataPermissionGranularityRowsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) SetSuccess(v bool) *DeleteDataPermissionGranularityRowsResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) SetTotalCount(v int32) *DeleteDataPermissionGranularityRowsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DeleteDataPermissionGranularityRowsResponseBody) Validate() error {
	return dara.Validate(s)
}
