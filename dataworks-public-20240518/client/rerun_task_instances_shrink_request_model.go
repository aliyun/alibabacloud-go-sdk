// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRerunTaskInstancesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *RerunTaskInstancesShrinkRequest
	GetComment() *string
	SetIdsShrink(v string) *RerunTaskInstancesShrinkRequest
	GetIdsShrink() *string
	SetUseLatestConfig(v bool) *RerunTaskInstancesShrinkRequest
	GetUseLatestConfig() *bool
}

type RerunTaskInstancesShrinkRequest struct {
	// The comment.
	//
	// example:
	//
	// this is a comment
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The list of IDs of the task instances to rerun. You can specify up to 100 IDs at a time. You can obtain the IDs from the PagingInfo.TaskInstances[].Id field in the response of the [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances) operation.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
	// Specifies whether to refresh the task configuration before rerunning the instance. A value of true indicates that the latest configuration of the task is used. Default value: false, which indicates that the current configuration of the instance is used.
	//
	// example:
	//
	// false
	UseLatestConfig *bool `json:"UseLatestConfig,omitempty" xml:"UseLatestConfig,omitempty"`
}

func (s RerunTaskInstancesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RerunTaskInstancesShrinkRequest) GoString() string {
	return s.String()
}

func (s *RerunTaskInstancesShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *RerunTaskInstancesShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *RerunTaskInstancesShrinkRequest) GetUseLatestConfig() *bool {
	return s.UseLatestConfig
}

func (s *RerunTaskInstancesShrinkRequest) SetComment(v string) *RerunTaskInstancesShrinkRequest {
	s.Comment = &v
	return s
}

func (s *RerunTaskInstancesShrinkRequest) SetIdsShrink(v string) *RerunTaskInstancesShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *RerunTaskInstancesShrinkRequest) SetUseLatestConfig(v bool) *RerunTaskInstancesShrinkRequest {
	s.UseLatestConfig = &v
	return s
}

func (s *RerunTaskInstancesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
