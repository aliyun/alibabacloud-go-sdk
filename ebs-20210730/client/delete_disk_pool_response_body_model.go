// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDiskPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiskCount(v int64) *DeleteDiskPoolResponseBody
	GetDiskCount() *int64
	SetRequestId(v string) *DeleteDiskPoolResponseBody
	GetRequestId() *string
}

type DeleteDiskPoolResponseBody struct {
	// The number of cloud disks in the DiskPool. If the value is greater than 0, the DiskPool cannot be released.
	//
	// example:
	//
	// 0
	DiskCount *int64 `json:"DiskCount,omitempty" xml:"DiskCount,omitempty"`
	// The request ID. This ID is returned regardless of whether the API call is successful.
	//
	// example:
	//
	// A1C00637-AC84-5EFD-89B5-D5CE39F0F2B1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteDiskPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDiskPoolResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDiskPoolResponseBody) GetDiskCount() *int64 {
	return s.DiskCount
}

func (s *DeleteDiskPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDiskPoolResponseBody) SetDiskCount(v int64) *DeleteDiskPoolResponseBody {
	s.DiskCount = &v
	return s
}

func (s *DeleteDiskPoolResponseBody) SetRequestId(v string) *DeleteDiskPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDiskPoolResponseBody) Validate() error {
	return dara.Validate(s)
}
