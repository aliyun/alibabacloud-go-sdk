// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSnapshotWarmupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableSnapshotWarmupResponseBody
	GetRequestId() *string
}

type DisableSnapshotWarmupResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DisableSnapshotWarmupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableSnapshotWarmupResponseBody) GoString() string {
	return s.String()
}

func (s *DisableSnapshotWarmupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableSnapshotWarmupResponseBody) SetRequestId(v string) *DisableSnapshotWarmupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableSnapshotWarmupResponseBody) Validate() error {
	return dara.Validate(s)
}
