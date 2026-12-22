// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *SubmitDerivedIndexRequestCommand) *SubmitDerivedIndexRequest
	GetCommand() *SubmitDerivedIndexRequestCommand
	SetOpTenantId(v int64) *SubmitDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitDerivedIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitDerivedIndexRequest
	GetProjectId() *int64
}

type SubmitDerivedIndexRequest struct {
	// The request command.
	//
	// This parameter is required.
	Command *SubmitDerivedIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operating user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. All derived metrics must belong to this project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to pass Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s SubmitDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexRequest) GetCommand() *SubmitDerivedIndexRequestCommand {
	return s.Command
}

func (s *SubmitDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitDerivedIndexRequest) SetCommand(v *SubmitDerivedIndexRequestCommand) *SubmitDerivedIndexRequest {
	s.Command = v
	return s
}

func (s *SubmitDerivedIndexRequest) SetOpTenantId(v int64) *SubmitDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitDerivedIndexRequest) SetOpUserId(v string) *SubmitDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitDerivedIndexRequest) SetProjectId(v int64) *SubmitDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitDerivedIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitDerivedIndexRequestCommand struct {
	// The list of derived metric IDs.
	//
	// This parameter is required.
	DerivedIndexIdList []*int64 `json:"DerivedIndexIdList,omitempty" xml:"DerivedIndexIdList,omitempty" type:"Repeated"`
	// Optional. The submission reason or change description. Recommended maximum length: 128 characters.
	//
	// example:
	//
	// Submit derived metrics
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
}

func (s SubmitDerivedIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexRequestCommand) GetDerivedIndexIdList() []*int64 {
	return s.DerivedIndexIdList
}

func (s *SubmitDerivedIndexRequestCommand) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *SubmitDerivedIndexRequestCommand) SetDerivedIndexIdList(v []*int64) *SubmitDerivedIndexRequestCommand {
	s.DerivedIndexIdList = v
	return s
}

func (s *SubmitDerivedIndexRequestCommand) SetSubmitComment(v string) *SubmitDerivedIndexRequestCommand {
	s.SubmitComment = &v
	return s
}

func (s *SubmitDerivedIndexRequestCommand) Validate() error {
	return dara.Validate(s)
}
