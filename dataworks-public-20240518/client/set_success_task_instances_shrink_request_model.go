// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetSuccessTaskInstancesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *SetSuccessTaskInstancesShrinkRequest
	GetComment() *string
	SetIdsShrink(v string) *SetSuccessTaskInstancesShrinkRequest
	GetIdsShrink() *string
}

type SetSuccessTaskInstancesShrinkRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The list of task instance IDs to be marked as successful. You can specify up to 100 IDs at a time. You can obtain the IDs from the `PagingInfo.TaskInstances[].Id` field in the response to the [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances) operation.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
}

func (s SetSuccessTaskInstancesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetSuccessTaskInstancesShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetSuccessTaskInstancesShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *SetSuccessTaskInstancesShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *SetSuccessTaskInstancesShrinkRequest) SetComment(v string) *SetSuccessTaskInstancesShrinkRequest {
	s.Comment = &v
	return s
}

func (s *SetSuccessTaskInstancesShrinkRequest) SetIdsShrink(v string) *SetSuccessTaskInstancesShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *SetSuccessTaskInstancesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
