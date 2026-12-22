// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *OfflineDerivedIndexRequestCommand) *OfflineDerivedIndexRequest
	GetCommand() *OfflineDerivedIndexRequestCommand
	SetOpTenantId(v int64) *OfflineDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineDerivedIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineDerivedIndexRequest
	GetProjectId() *int64
}

type OfflineDerivedIndexRequest struct {
	// The request command.
	//
	// This parameter is required.
	Command *OfflineDerivedIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operation user.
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

func (s OfflineDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexRequest) GetCommand() *OfflineDerivedIndexRequestCommand {
	return s.Command
}

func (s *OfflineDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineDerivedIndexRequest) SetCommand(v *OfflineDerivedIndexRequestCommand) *OfflineDerivedIndexRequest {
	s.Command = v
	return s
}

func (s *OfflineDerivedIndexRequest) SetOpTenantId(v int64) *OfflineDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineDerivedIndexRequest) SetOpUserId(v string) *OfflineDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineDerivedIndexRequest) SetProjectId(v int64) *OfflineDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineDerivedIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OfflineDerivedIndexRequestCommand struct {
	// The list of derived metric IDs.
	//
	// This parameter is required.
	DerivedIndexIdList []*int64 `json:"DerivedIndexIdList,omitempty" xml:"DerivedIndexIdList,omitempty" type:"Repeated"`
	// Optional. The reason for taking offline or the change description. Up to 128 characters. An empty string is used when omitted.
	//
	// example:
	//
	// Take derived metrics offline
	OfflineComment *string `json:"OfflineComment,omitempty" xml:"OfflineComment,omitempty"`
}

func (s OfflineDerivedIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s OfflineDerivedIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *OfflineDerivedIndexRequestCommand) GetDerivedIndexIdList() []*int64 {
	return s.DerivedIndexIdList
}

func (s *OfflineDerivedIndexRequestCommand) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineDerivedIndexRequestCommand) SetDerivedIndexIdList(v []*int64) *OfflineDerivedIndexRequestCommand {
	s.DerivedIndexIdList = v
	return s
}

func (s *OfflineDerivedIndexRequestCommand) SetOfflineComment(v string) *OfflineDerivedIndexRequestCommand {
	s.OfflineComment = &v
	return s
}

func (s *OfflineDerivedIndexRequestCommand) Validate() error {
	return dara.Validate(s)
}
