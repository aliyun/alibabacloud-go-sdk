// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitMergeRequestResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGitMergeRequest(v *GetGitMergeRequestResponseBodyGitMergeRequest) *GetGitMergeRequestResponseBody
	GetGitMergeRequest() *GetGitMergeRequestResponseBodyGitMergeRequest
	SetRequestId(v string) *GetGitMergeRequestResponseBody
	GetRequestId() *string
}

type GetGitMergeRequestResponseBody struct {
	// The resource details.
	//
	// example:
	//
	// example
	GitMergeRequest *GetGitMergeRequestResponseBodyGitMergeRequest `json:"GitMergeRequest,omitempty" xml:"GitMergeRequest,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetGitMergeRequestResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetGitMergeRequestResponseBody) GoString() string {
	return s.String()
}

func (s *GetGitMergeRequestResponseBody) GetGitMergeRequest() *GetGitMergeRequestResponseBodyGitMergeRequest {
	return s.GitMergeRequest
}

func (s *GetGitMergeRequestResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetGitMergeRequestResponseBody) SetGitMergeRequest(v *GetGitMergeRequestResponseBodyGitMergeRequest) *GetGitMergeRequestResponseBody {
	s.GitMergeRequest = v
	return s
}

func (s *GetGitMergeRequestResponseBody) SetRequestId(v string) *GetGitMergeRequestResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetGitMergeRequestResponseBody) Validate() error {
	if s.GitMergeRequest != nil {
		if err := s.GitMergeRequest.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetGitMergeRequestResponseBodyGitMergeRequest struct {
	// The list of conflicting objects.
	//
	// example:
	//
	// ["daily_orders:a4df0dcc"]
	Conflicts []*string `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// The creation time in milliseconds.
	//
	// example:
	//
	// 1
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator.
	//
	// example:
	//
	// example
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The time when the merge execution ends, represented as a UNIX timestamp in milliseconds. This field is empty if the end time has not been recorded.
	//
	// example:
	//
	// 1720000060000
	FinishTime *int64 `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The configuration ID of the associated Git repository.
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
	// The source commit ID used for preview anchoring.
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
	// The target commit ID used for preview anchoring.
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

func (s GetGitMergeRequestResponseBodyGitMergeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetGitMergeRequestResponseBodyGitMergeRequest) GoString() string {
	return s.String()
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetConflicts() []*string {
	return s.Conflicts
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetCreator() *string {
	return s.Creator
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetFinishTime() *int64 {
	return s.FinishTime
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetGitRepositoryId() *string {
	return s.GitRepositoryId
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetId() *string {
	return s.Id
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetMessage() *string {
	return s.Message
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetSourceBranchCommitId() *string {
	return s.SourceBranchCommitId
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetSourceBranchName() *string {
	return s.SourceBranchName
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetStatus() *string {
	return s.Status
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetTargetBranchCommitId() *string {
	return s.TargetBranchCommitId
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) GetTargetBranchName() *string {
	return s.TargetBranchName
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetConflicts(v []*string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.Conflicts = v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetCreateTime(v int64) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.CreateTime = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetCreator(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.Creator = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetFinishTime(v int64) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.FinishTime = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetGitRepositoryId(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.GitRepositoryId = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetId(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.Id = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetMessage(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.Message = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetProjectId(v int64) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.ProjectId = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetSourceBranchCommitId(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.SourceBranchCommitId = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetSourceBranchName(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.SourceBranchName = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetStatus(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.Status = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetTargetBranchCommitId(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.TargetBranchCommitId = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) SetTargetBranchName(v string) *GetGitMergeRequestResponseBodyGitMergeRequest {
	s.TargetBranchName = &v
	return s
}

func (s *GetGitMergeRequestResponseBodyGitMergeRequest) Validate() error {
	return dara.Validate(s)
}
