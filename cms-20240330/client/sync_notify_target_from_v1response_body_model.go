// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1ResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SyncNotifyTargetFromV1ResponseBody
	GetRequestId() *string
}

type SyncNotifyTargetFromV1ResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7b1c92d4-53ae-4f06-9a38-c2d870e165b9
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SyncNotifyTargetFromV1ResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1ResponseBody) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1ResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SyncNotifyTargetFromV1ResponseBody) SetRequestId(v string) *SyncNotifyTargetFromV1ResponseBody {
	s.RequestId = &v
	return s
}

func (s *SyncNotifyTargetFromV1ResponseBody) Validate() error {
	return dara.Validate(s)
}
