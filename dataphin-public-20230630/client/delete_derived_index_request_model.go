// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *DeleteDerivedIndexRequestCommand) *DeleteDerivedIndexRequest
	GetCommand() *DeleteDerivedIndexRequestCommand
	SetOpTenantId(v int64) *DeleteDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteDerivedIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteDerivedIndexRequest
	GetProjectId() *int64
}

type DeleteDerivedIndexRequest struct {
	// The request command.
	//
	// This parameter is required.
	Command *DeleteDerivedIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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
	// Required. The positive integer ID of the target project. All derived metrics must belong to this project. Basic mode operates on the production environment, and standard mode operates on the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexRequest) GetCommand() *DeleteDerivedIndexRequestCommand {
	return s.Command
}

func (s *DeleteDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteDerivedIndexRequest) SetCommand(v *DeleteDerivedIndexRequestCommand) *DeleteDerivedIndexRequest {
	s.Command = v
	return s
}

func (s *DeleteDerivedIndexRequest) SetOpTenantId(v int64) *DeleteDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteDerivedIndexRequest) SetOpUserId(v string) *DeleteDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteDerivedIndexRequest) SetProjectId(v int64) *DeleteDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteDerivedIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteDerivedIndexRequestCommand struct {
	// Optional. The reason for deletion or change description. Maximum of 128 characters. An empty string is used if omitted.
	//
	// example:
	//
	// Delete derived metric
	DeleteComment *string `json:"DeleteComment,omitempty" xml:"DeleteComment,omitempty"`
	// The list of derived metric IDs.
	//
	// This parameter is required.
	DerivedIndexIdList []*int64 `json:"DerivedIndexIdList,omitempty" xml:"DerivedIndexIdList,omitempty" type:"Repeated"`
}

func (s DeleteDerivedIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s DeleteDerivedIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *DeleteDerivedIndexRequestCommand) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteDerivedIndexRequestCommand) GetDerivedIndexIdList() []*int64 {
	return s.DerivedIndexIdList
}

func (s *DeleteDerivedIndexRequestCommand) SetDeleteComment(v string) *DeleteDerivedIndexRequestCommand {
	s.DeleteComment = &v
	return s
}

func (s *DeleteDerivedIndexRequestCommand) SetDerivedIndexIdList(v []*int64) *DeleteDerivedIndexRequestCommand {
	s.DerivedIndexIdList = v
	return s
}

func (s *DeleteDerivedIndexRequestCommand) Validate() error {
	return dara.Validate(s)
}
