// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetSuccessTaskInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *SetSuccessTaskInstancesRequest
	GetComment() *string
	SetIds(v []*int64) *SetSuccessTaskInstancesRequest
	GetIds() []*int64
}

type SetSuccessTaskInstancesRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The list of task instance IDs to be marked as successful. You can specify up to 100 IDs at a time. You can obtain the IDs from the `PagingInfo.TaskInstances[].Id` field in the response to the [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances) operation.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
}

func (s SetSuccessTaskInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s SetSuccessTaskInstancesRequest) GoString() string {
	return s.String()
}

func (s *SetSuccessTaskInstancesRequest) GetComment() *string {
	return s.Comment
}

func (s *SetSuccessTaskInstancesRequest) GetIds() []*int64 {
	return s.Ids
}

func (s *SetSuccessTaskInstancesRequest) SetComment(v string) *SetSuccessTaskInstancesRequest {
	s.Comment = &v
	return s
}

func (s *SetSuccessTaskInstancesRequest) SetIds(v []*int64) *SetSuccessTaskInstancesRequest {
	s.Ids = v
	return s
}

func (s *SetSuccessTaskInstancesRequest) Validate() error {
	return dara.Validate(s)
}
