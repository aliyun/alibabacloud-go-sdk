// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpsertDataPermissionGranularityRowsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGranularityId(v string) *UpsertDataPermissionGranularityRowsResponseBody
	GetGranularityId() *string
	SetRequestId(v string) *UpsertDataPermissionGranularityRowsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpsertDataPermissionGranularityRowsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *UpsertDataPermissionGranularityRowsResponseBody
	GetTotalCount() *int32
	SetUpsertedCount(v int32) *UpsertDataPermissionGranularityRowsResponseBody
	GetUpsertedCount() *int32
}

type UpsertDataPermissionGranularityRowsResponseBody struct {
	// The unique identifier of the permission granularity corresponding to this write operation.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The unique identifier of the request. It is used to associate the request with server logs.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates a successful response. If the request fails, an error response is returned.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of authorization data rows in the managed authorization table after this write operation is completed.
	//
	// example:
	//
	// 25
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The number of authorization data rows that are successfully inserted or updated in this request.
	//
	// example:
	//
	// 2
	UpsertedCount *int32 `json:"UpsertedCount,omitempty" xml:"UpsertedCount,omitempty"`
}

func (s UpsertDataPermissionGranularityRowsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpsertDataPermissionGranularityRowsResponseBody) GoString() string {
	return s.String()
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) GetGranularityId() *string {
	return s.GranularityId
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) GetUpsertedCount() *int32 {
	return s.UpsertedCount
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) SetGranularityId(v string) *UpsertDataPermissionGranularityRowsResponseBody {
	s.GranularityId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) SetRequestId(v string) *UpsertDataPermissionGranularityRowsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) SetSuccess(v bool) *UpsertDataPermissionGranularityRowsResponseBody {
	s.Success = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) SetTotalCount(v int32) *UpsertDataPermissionGranularityRowsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) SetUpsertedCount(v int32) *UpsertDataPermissionGranularityRowsResponseBody {
	s.UpsertedCount = &v
	return s
}

func (s *UpsertDataPermissionGranularityRowsResponseBody) Validate() error {
	return dara.Validate(s)
}
