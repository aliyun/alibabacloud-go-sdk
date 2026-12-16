// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTaskInstanceDependenciesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *RemoveTaskInstanceDependenciesShrinkRequest
	GetComment() *string
	SetId(v int64) *RemoveTaskInstanceDependenciesShrinkRequest
	GetId() *int64
	SetUpstreamTaskInstanceIdsShrink(v string) *RemoveTaskInstanceDependenciesShrinkRequest
	GetUpstreamTaskInstanceIdsShrink() *string
}

type RemoveTaskInstanceDependenciesShrinkRequest struct {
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
	UpstreamTaskInstanceIdsShrink *string `json:"UpstreamTaskInstanceIds,omitempty" xml:"UpstreamTaskInstanceIds,omitempty"`
}

func (s RemoveTaskInstanceDependenciesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveTaskInstanceDependenciesShrinkRequest) GoString() string {
	return s.String()
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) GetId() *int64 {
	return s.Id
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) GetUpstreamTaskInstanceIdsShrink() *string {
	return s.UpstreamTaskInstanceIdsShrink
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) SetComment(v string) *RemoveTaskInstanceDependenciesShrinkRequest {
	s.Comment = &v
	return s
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) SetId(v int64) *RemoveTaskInstanceDependenciesShrinkRequest {
	s.Id = &v
	return s
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) SetUpstreamTaskInstanceIdsShrink(v string) *RemoveTaskInstanceDependenciesShrinkRequest {
	s.UpstreamTaskInstanceIdsShrink = &v
	return s
}

func (s *RemoveTaskInstanceDependenciesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
