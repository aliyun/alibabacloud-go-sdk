// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceDataPermissionUserGranularityRowsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAddedCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetAddedCount() *int32
	SetCurrentRowCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetCurrentRowCount() *int32
	SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetCustomerUserId() *string
	SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetGranularityId() *string
	SetPreviousRowCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetPreviousRowCount() *int32
	SetRemovedCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetRemovedCount() *int32
	SetRequestId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ReplaceDataPermissionUserGranularityRowsResponseBody
	GetSuccess() *bool
}

type ReplaceDataPermissionUserGranularityRowsResponseBody struct {
	// The number of authorization rows added in this overwrite operation compared to the original set.
	//
	// example:
	//
	// 1
	AddedCount *int32 `json:"AddedCount,omitempty" xml:"AddedCount,omitempty"`
	// The number of authorization rows for the user at this granularity after the overwrite operation.
	//
	// example:
	//
	// 2
	CurrentRowCount *int32 `json:"CurrentRowCount,omitempty" xml:"CurrentRowCount,omitempty"`
	// The ID of the business system user corresponding to this overwrite operation.
	//
	// example:
	//
	// emp_001
	CustomerUserId *string `json:"CustomerUserId,omitempty" xml:"CustomerUserId,omitempty"`
	// The unique identifier of the permission granularity corresponding to this overwrite operation.
	//
	// example:
	//
	// dpgran_01j8example001
	GranularityId *string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty"`
	// The number of authorization rows for the user at this granularity before the overwrite operation.
	//
	// example:
	//
	// 1
	PreviousRowCount *int32 `json:"PreviousRowCount,omitempty" xml:"PreviousRowCount,omitempty"`
	// The number of authorization rows removed in this overwrite operation compared to the original set.
	//
	// example:
	//
	// 0
	RemovedCount *int32 `json:"RemovedCount,omitempty" xml:"RemovedCount,omitempty"`
	// The unique identifier of the request. It is used to associate the request with server logs.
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
}

func (s ReplaceDataPermissionUserGranularityRowsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReplaceDataPermissionUserGranularityRowsResponseBody) GoString() string {
	return s.String()
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetAddedCount() *int32 {
	return s.AddedCount
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetCurrentRowCount() *int32 {
	return s.CurrentRowCount
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetCustomerUserId() *string {
	return s.CustomerUserId
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetGranularityId() *string {
	return s.GranularityId
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetPreviousRowCount() *int32 {
	return s.PreviousRowCount
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetRemovedCount() *int32 {
	return s.RemovedCount
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetAddedCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.AddedCount = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetCurrentRowCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.CurrentRowCount = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetCustomerUserId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.CustomerUserId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetGranularityId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.GranularityId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetPreviousRowCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.PreviousRowCount = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetRemovedCount(v int32) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.RemovedCount = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetRequestId(v string) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) SetSuccess(v bool) *ReplaceDataPermissionUserGranularityRowsResponseBody {
	s.Success = &v
	return s
}

func (s *ReplaceDataPermissionUserGranularityRowsResponseBody) Validate() error {
	return dara.Validate(s)
}
