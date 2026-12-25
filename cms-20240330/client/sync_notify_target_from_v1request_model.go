// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1Request interface {
	dara.Model
	String() string
	GoString() string
	SetMergeStrategy(v string) *SyncNotifyTargetFromV1Request
	GetMergeStrategy() *string
}

type SyncNotifyTargetFromV1Request struct {
	// The merge strategy used when synchronizing notification recipients. Valid values:
	//
	// - `MERGE_BY_ID`: Merges by identifier. Webhooks are merged by a combination of identifier and type.
	//
	// - `MERGE_BY_NAME`: Merges by the preceding rules first, and then by name.
	//
	// Default value: `MERGE_BY_ID`.
	//
	// example:
	//
	// MERGE_BY_ID
	MergeStrategy *string `json:"mergeStrategy,omitempty" xml:"mergeStrategy,omitempty"`
}

func (s SyncNotifyTargetFromV1Request) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1Request) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1Request) GetMergeStrategy() *string {
	return s.MergeStrategy
}

func (s *SyncNotifyTargetFromV1Request) SetMergeStrategy(v string) *SyncNotifyTargetFromV1Request {
	s.MergeStrategy = &v
	return s
}

func (s *SyncNotifyTargetFromV1Request) Validate() error {
	return dara.Validate(s)
}
