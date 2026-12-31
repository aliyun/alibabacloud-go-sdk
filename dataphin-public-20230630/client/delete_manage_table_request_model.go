// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManageTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteCommand(v *DeleteManageTableRequestDeleteCommand) *DeleteManageTableRequest
	GetDeleteCommand() *DeleteManageTableRequestDeleteCommand
	SetOpTenantId(v int64) *DeleteManageTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteManageTableRequest
	GetOpUserId() *string
	SetProjectId(v string) *DeleteManageTableRequest
	GetProjectId() *string
}

type DeleteManageTableRequest struct {
	// The table deletion command.
	DeleteCommand *DeleteManageTableRequestDeleteCommand `json:"DeleteCommand,omitempty" xml:"DeleteCommand,omitempty" type:"Struct"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1231
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteManageTableRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteManageTableRequest) GoString() string {
	return s.String()
}

func (s *DeleteManageTableRequest) GetDeleteCommand() *DeleteManageTableRequestDeleteCommand {
	return s.DeleteCommand
}

func (s *DeleteManageTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteManageTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteManageTableRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *DeleteManageTableRequest) SetDeleteCommand(v *DeleteManageTableRequestDeleteCommand) *DeleteManageTableRequest {
	s.DeleteCommand = v
	return s
}

func (s *DeleteManageTableRequest) SetOpTenantId(v int64) *DeleteManageTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteManageTableRequest) SetOpUserId(v string) *DeleteManageTableRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteManageTableRequest) SetProjectId(v string) *DeleteManageTableRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteManageTableRequest) Validate() error {
	if s.DeleteCommand != nil {
		if err := s.DeleteCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteManageTableRequestDeleteCommand struct {
	// The table management ID (table GUID).
	//
	// example:
	//
	// t_1011
	TableManageId *string `json:"TableManageId,omitempty" xml:"TableManageId,omitempty"`
	// The table name. This parameter is used for reverse lookup when the GUID is not provided.
	//
	// example:
	//
	// t_test
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s DeleteManageTableRequestDeleteCommand) String() string {
	return dara.Prettify(s)
}

func (s DeleteManageTableRequestDeleteCommand) GoString() string {
	return s.String()
}

func (s *DeleteManageTableRequestDeleteCommand) GetTableManageId() *string {
	return s.TableManageId
}

func (s *DeleteManageTableRequestDeleteCommand) GetTableName() *string {
	return s.TableName
}

func (s *DeleteManageTableRequestDeleteCommand) SetTableManageId(v string) *DeleteManageTableRequestDeleteCommand {
	s.TableManageId = &v
	return s
}

func (s *DeleteManageTableRequestDeleteCommand) SetTableName(v string) *DeleteManageTableRequestDeleteCommand {
	s.TableName = &v
	return s
}

func (s *DeleteManageTableRequestDeleteCommand) Validate() error {
	return dara.Validate(s)
}
