// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopTaskInstancesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *StopTaskInstancesShrinkRequest
	GetComment() *string
	SetIdsShrink(v string) *StopTaskInstancesShrinkRequest
	GetIdsShrink() *string
}

type StopTaskInstancesShrinkRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The IDs of the task instances to stop. You can specify up to 100 IDs per request. You can obtain the IDs from the `PagingInfo.TaskInstances[].Id` field in the response to [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances).
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
}

func (s StopTaskInstancesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s StopTaskInstancesShrinkRequest) GoString() string {
	return s.String()
}

func (s *StopTaskInstancesShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *StopTaskInstancesShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *StopTaskInstancesShrinkRequest) SetComment(v string) *StopTaskInstancesShrinkRequest {
	s.Comment = &v
	return s
}

func (s *StopTaskInstancesShrinkRequest) SetIdsShrink(v string) *StopTaskInstancesShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *StopTaskInstancesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
