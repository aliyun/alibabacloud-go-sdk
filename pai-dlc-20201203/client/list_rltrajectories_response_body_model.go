// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLTrajectoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *ListRLTrajectoriesResponseBody
	GetJobId() *string
	SetPageNumber(v int32) *ListRLTrajectoriesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLTrajectoriesResponseBody
	GetPageSize() *int32
	SetPromptUid(v string) *ListRLTrajectoriesResponseBody
	GetPromptUid() *string
	SetRequestId(v string) *ListRLTrajectoriesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListRLTrajectoriesResponseBody
	GetTotalCount() *int32
	SetTrajectories(v []*RLTrajectory) *ListRLTrajectoriesResponseBody
	GetTrajectories() []*RLTrajectory
}

type ListRLTrajectoriesResponseBody struct {
	// The job ID.
	//
	// example:
	//
	// dlc********
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The effective page number. If pagination parameters are not specified, the default value 1 is used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The effective number of entries per page. If pagination parameters are not specified, the default value 10 is used.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sample UID.
	//
	// example:
	//
	// 3afcfbdf-3956-4ab2-b9cb-f9c204b8fc9c
	PromptUid *string `json:"PromptUid,omitempty" xml:"PromptUid,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of trajectories under the UID before pagination. This is an exact value, unless Truncated is true, in which case it represents a lower bound.
	//
	// example:
	//
	// 16
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The list of trajectories on the current page, sorted in ascending order by SampleIndex.
	Trajectories []*RLTrajectory `json:"Trajectories,omitempty" xml:"Trajectories,omitempty" type:"Repeated"`
}

func (s ListRLTrajectoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListRLTrajectoriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListRLTrajectoriesResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *ListRLTrajectoriesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLTrajectoriesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLTrajectoriesResponseBody) GetPromptUid() *string {
	return s.PromptUid
}

func (s *ListRLTrajectoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListRLTrajectoriesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListRLTrajectoriesResponseBody) GetTrajectories() []*RLTrajectory {
	return s.Trajectories
}

func (s *ListRLTrajectoriesResponseBody) SetJobId(v string) *ListRLTrajectoriesResponseBody {
	s.JobId = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetPageNumber(v int32) *ListRLTrajectoriesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetPageSize(v int32) *ListRLTrajectoriesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetPromptUid(v string) *ListRLTrajectoriesResponseBody {
	s.PromptUid = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetRequestId(v string) *ListRLTrajectoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetTotalCount(v int32) *ListRLTrajectoriesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListRLTrajectoriesResponseBody) SetTrajectories(v []*RLTrajectory) *ListRLTrajectoriesResponseBody {
	s.Trajectories = v
	return s
}

func (s *ListRLTrajectoriesResponseBody) Validate() error {
	if s.Trajectories != nil {
		for _, item := range s.Trajectories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
