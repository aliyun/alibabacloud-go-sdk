// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListGitMergeRequestsResponseBodyPagingInfo) *ListGitMergeRequestsResponseBody
	GetPagingInfo() *ListGitMergeRequestsResponseBodyPagingInfo
	SetRequestId(v string) *ListGitMergeRequestsResponseBody
	GetRequestId() *string
}

type ListGitMergeRequestsResponseBody struct {
	// The pagination information.
	//
	// example:
	//
	// example
	PagingInfo *ListGitMergeRequestsResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGitMergeRequestsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestsResponseBody) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestsResponseBody) GetPagingInfo() *ListGitMergeRequestsResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListGitMergeRequestsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGitMergeRequestsResponseBody) SetPagingInfo(v *ListGitMergeRequestsResponseBodyPagingInfo) *ListGitMergeRequestsResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListGitMergeRequestsResponseBody) SetRequestId(v string) *ListGitMergeRequestsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGitMergeRequestsResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGitMergeRequestsResponseBodyPagingInfo struct {
	// The resources on the current page.
	//
	// example:
	//
	// example
	GitMergeRequests []*ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests `json:"GitMergeRequests,omitempty" xml:"GitMergeRequests,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListGitMergeRequestsResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestsResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) GetGitMergeRequests() []*ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	return s.GitMergeRequests
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) SetGitMergeRequests(v []*ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) *ListGitMergeRequestsResponseBodyPagingInfo {
	s.GitMergeRequests = v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) SetPageNumber(v int32) *ListGitMergeRequestsResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) SetPageSize(v int32) *ListGitMergeRequestsResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) SetTotalCount(v int32) *ListGitMergeRequestsResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfo) Validate() error {
	if s.GitMergeRequests != nil {
		for _, item := range s.GitMergeRequests {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests struct {
	// The list of conflicting objects.
	//
	// example:
	//
	// ["daily_orders:a4df0dcc"]
	Conflicts []*string `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// The time when the merge request was created. Unit: milliseconds.
	//
	// example:
	//
	// 1
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator of the merge request.
	//
	// example:
	//
	// example
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The time when the merge execution ended. The value is a UNIX timestamp in milliseconds. This field is empty if the end time is not recorded.
	//
	// example:
	//
	// 1720000060000
	FinishTime *int64 `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The ID of the code repository configuration to which the merge request belongs.
	//
	// example:
	//
	// example
	GitRepositoryId *string `json:"GitRepositoryId,omitempty" xml:"GitRepositoryId,omitempty"`
	// The merge request ID.
	//
	// example:
	//
	// example
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The reason for the failure.
	//
	// example:
	//
	// example
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 1
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The source commit anchored for preview.
	//
	// example:
	//
	// example
	SourceBranchCommitId *string `json:"SourceBranchCommitId,omitempty" xml:"SourceBranchCommitId,omitempty"`
	// The name of the source branch.
	//
	// example:
	//
	// example
	SourceBranchName *string `json:"SourceBranchName,omitempty" xml:"SourceBranchName,omitempty"`
	// The status of the merge request.
	//
	// example:
	//
	// example
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The target commit anchored for preview.
	//
	// example:
	//
	// example
	TargetBranchCommitId *string `json:"TargetBranchCommitId,omitempty" xml:"TargetBranchCommitId,omitempty"`
	// The target branch name saved by the system.
	//
	// example:
	//
	// example
	TargetBranchName *string `json:"TargetBranchName,omitempty" xml:"TargetBranchName,omitempty"`
}

func (s ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetConflicts() []*string {
	return s.Conflicts
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetCreator() *string {
	return s.Creator
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetFinishTime() *int64 {
	return s.FinishTime
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetId() *string {
	return s.Id
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetMessage() *string {
	return s.Message
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetSourceBranchCommitId() *string {
	return s.SourceBranchCommitId
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetSourceBranchName() *string {
	return s.SourceBranchName
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetStatus() *string {
	return s.Status
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetTargetBranchCommitId() *string {
	return s.TargetBranchCommitId
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) GetTargetBranchName() *string {
	return s.TargetBranchName
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetConflicts(v []*string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.Conflicts = v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetCreateTime(v int64) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.CreateTime = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetCreator(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.Creator = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetFinishTime(v int64) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.FinishTime = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetGitRepositoryId(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.GitRepositoryId = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetId(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.Id = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetMessage(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.Message = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetProjectId(v int64) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.ProjectId = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetSourceBranchCommitId(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.SourceBranchCommitId = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetSourceBranchName(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.SourceBranchName = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetStatus(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.Status = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetTargetBranchCommitId(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.TargetBranchCommitId = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) SetTargetBranchName(v string) *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests {
	s.TargetBranchName = &v
	return s
}

func (s *ListGitMergeRequestsResponseBodyPagingInfoGitMergeRequests) Validate() error {
	return dara.Validate(s)
}
