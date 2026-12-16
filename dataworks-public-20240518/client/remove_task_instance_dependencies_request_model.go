// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTaskInstanceDependenciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *RemoveTaskInstanceDependenciesRequest
	GetComment() *string
	SetId(v int64) *RemoveTaskInstanceDependenciesRequest
	GetId() *int64
	SetUpstreamTaskInstanceIds(v []*int64) *RemoveTaskInstanceDependenciesRequest
	GetUpstreamTaskInstanceIds() []*int64
}

type RemoveTaskInstanceDependenciesRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ID of the downstream task instance from which you want to remove upstream dependencies. You can obtain the ID from PagingInfo.TaskInstances[].Id in the response of [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances).
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The IDs of the upstream task instances from which you want to remove dependencies. You can specify up to 100 IDs at a time. You can obtain the IDs from PagingInfo.UpstreamTaskInstances[].TaskInstance.Id in the response of [ListUpstreamTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListUpstreamTaskInstances).
	UpstreamTaskInstanceIds []*int64 `json:"UpstreamTaskInstanceIds,omitempty" xml:"UpstreamTaskInstanceIds,omitempty" type:"Repeated"`
}

func (s RemoveTaskInstanceDependenciesRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveTaskInstanceDependenciesRequest) GoString() string {
	return s.String()
}

func (s *RemoveTaskInstanceDependenciesRequest) GetComment() *string {
	return s.Comment
}

func (s *RemoveTaskInstanceDependenciesRequest) GetId() *int64 {
	return s.Id
}

func (s *RemoveTaskInstanceDependenciesRequest) GetUpstreamTaskInstanceIds() []*int64 {
	return s.UpstreamTaskInstanceIds
}

func (s *RemoveTaskInstanceDependenciesRequest) SetComment(v string) *RemoveTaskInstanceDependenciesRequest {
	s.Comment = &v
	return s
}

func (s *RemoveTaskInstanceDependenciesRequest) SetId(v int64) *RemoveTaskInstanceDependenciesRequest {
	s.Id = &v
	return s
}

func (s *RemoveTaskInstanceDependenciesRequest) SetUpstreamTaskInstanceIds(v []*int64) *RemoveTaskInstanceDependenciesRequest {
	s.UpstreamTaskInstanceIds = v
	return s
}

func (s *RemoveTaskInstanceDependenciesRequest) Validate() error {
	return dara.Validate(s)
}
