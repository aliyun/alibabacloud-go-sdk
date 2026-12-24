// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1ManuallyRequest interface {
	dara.Model
	String() string
	GoString() string
}

type SyncNotifyTargetFromV1ManuallyRequest struct {
}

func (s SyncNotifyTargetFromV1ManuallyRequest) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1ManuallyRequest) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1ManuallyRequest) Validate() error {
	return dara.Validate(s)
}
