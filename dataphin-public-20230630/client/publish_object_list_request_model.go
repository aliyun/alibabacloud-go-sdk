// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishObjectListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *PublishObjectListRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *PublishObjectListRequest
	GetOpUserId() *string
	SetPublishCommand(v *PublishObjectListRequestPublishCommand) *PublishObjectListRequest
	GetPublishCommand() *PublishObjectListRequestPublishCommand
}

type PublishObjectListRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The publish command.
	//
	// This parameter is required.
	PublishCommand *PublishObjectListRequestPublishCommand `json:"PublishCommand,omitempty" xml:"PublishCommand,omitempty" type:"Struct"`
}

func (s PublishObjectListRequest) String() string {
	return dara.Prettify(s)
}

func (s PublishObjectListRequest) GoString() string {
	return s.String()
}

func (s *PublishObjectListRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *PublishObjectListRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *PublishObjectListRequest) GetPublishCommand() *PublishObjectListRequestPublishCommand {
	return s.PublishCommand
}

func (s *PublishObjectListRequest) SetOpTenantId(v int64) *PublishObjectListRequest {
	s.OpTenantId = &v
	return s
}

func (s *PublishObjectListRequest) SetOpUserId(v string) *PublishObjectListRequest {
	s.OpUserId = &v
	return s
}

func (s *PublishObjectListRequest) SetPublishCommand(v *PublishObjectListRequestPublishCommand) *PublishObjectListRequest {
	s.PublishCommand = v
	return s
}

func (s *PublishObjectListRequest) Validate() error {
	if s.PublishCommand != nil {
		if err := s.PublishCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PublishObjectListRequestPublishCommand struct {
	// The publish remark.
	//
	// example:
	//
	// Publish
	ApplyReason *string `json:"ApplyReason,omitempty" xml:"ApplyReason,omitempty"`
	// The publish comment. The maximum string length is 1,024 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Publish
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Specifies whether to enable publish approval. Default value: false.
	//
	// example:
	//
	// true
	OpenPublishApprove *bool `json:"OpenPublishApprove,omitempty" xml:"OpenPublishApprove,omitempty"`
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234567
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of IDs for the pending submit records to be published. A maximum of 50 submit IDs are supported.
	//
	// This parameter is required.
	SubmitIdList []*int64 `json:"SubmitIdList,omitempty" xml:"SubmitIdList,omitempty" type:"Repeated"`
}

func (s PublishObjectListRequestPublishCommand) String() string {
	return dara.Prettify(s)
}

func (s PublishObjectListRequestPublishCommand) GoString() string {
	return s.String()
}

func (s *PublishObjectListRequestPublishCommand) GetApplyReason() *string {
	return s.ApplyReason
}

func (s *PublishObjectListRequestPublishCommand) GetComment() *string {
	return s.Comment
}

func (s *PublishObjectListRequestPublishCommand) GetOpenPublishApprove() *bool {
	return s.OpenPublishApprove
}

func (s *PublishObjectListRequestPublishCommand) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *PublishObjectListRequestPublishCommand) GetSubmitIdList() []*int64 {
	return s.SubmitIdList
}

func (s *PublishObjectListRequestPublishCommand) SetApplyReason(v string) *PublishObjectListRequestPublishCommand {
	s.ApplyReason = &v
	return s
}

func (s *PublishObjectListRequestPublishCommand) SetComment(v string) *PublishObjectListRequestPublishCommand {
	s.Comment = &v
	return s
}

func (s *PublishObjectListRequestPublishCommand) SetOpenPublishApprove(v bool) *PublishObjectListRequestPublishCommand {
	s.OpenPublishApprove = &v
	return s
}

func (s *PublishObjectListRequestPublishCommand) SetProjectId(v int64) *PublishObjectListRequestPublishCommand {
	s.ProjectId = &v
	return s
}

func (s *PublishObjectListRequestPublishCommand) SetSubmitIdList(v []*int64) *PublishObjectListRequestPublishCommand {
	s.SubmitIdList = v
	return s
}

func (s *PublishObjectListRequestPublishCommand) Validate() error {
	return dara.Validate(s)
}
