// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearKgDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClearCommand(v *ClearKgDataRequestClearCommand) *ClearKgDataRequest
	GetClearCommand() *ClearKgDataRequestClearCommand
	SetOpTenantId(v int64) *ClearKgDataRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ClearKgDataRequest
	GetOpUserId() *string
}

type ClearKgDataRequest struct {
	// The command to clear the knowledge graph data.
	//
	// This parameter is required.
	ClearCommand *ClearKgDataRequestClearCommand `json:"ClearCommand,omitempty" xml:"ClearCommand,omitempty" type:"Struct"`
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
}

func (s ClearKgDataRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearKgDataRequest) GoString() string {
	return s.String()
}

func (s *ClearKgDataRequest) GetClearCommand() *ClearKgDataRequestClearCommand {
	return s.ClearCommand
}

func (s *ClearKgDataRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ClearKgDataRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ClearKgDataRequest) SetClearCommand(v *ClearKgDataRequestClearCommand) *ClearKgDataRequest {
	s.ClearCommand = v
	return s
}

func (s *ClearKgDataRequest) SetOpTenantId(v int64) *ClearKgDataRequest {
	s.OpTenantId = &v
	return s
}

func (s *ClearKgDataRequest) SetOpUserId(v string) *ClearKgDataRequest {
	s.OpUserId = &v
	return s
}

func (s *ClearKgDataRequest) Validate() error {
	if s.ClearCommand != nil {
		if err := s.ClearCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ClearKgDataRequestClearCommand struct {
	// The selected entity type codes.
	EntityTypeCodes []*string `json:"EntityTypeCodes,omitempty" xml:"EntityTypeCodes,omitempty" type:"Repeated"`
	// Specifies whether to resume the failed original tasks in the current workspace.
	IsRetry *bool `json:"IsRetry,omitempty" xml:"IsRetry,omitempty"`
	// The selected relation type codes.
	RelationTypeCodes []*string `json:"RelationTypeCodes,omitempty" xml:"RelationTypeCodes,omitempty" type:"Repeated"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// wk01
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ClearKgDataRequestClearCommand) String() string {
	return dara.Prettify(s)
}

func (s ClearKgDataRequestClearCommand) GoString() string {
	return s.String()
}

func (s *ClearKgDataRequestClearCommand) GetEntityTypeCodes() []*string {
	return s.EntityTypeCodes
}

func (s *ClearKgDataRequestClearCommand) GetIsRetry() *bool {
	return s.IsRetry
}

func (s *ClearKgDataRequestClearCommand) GetRelationTypeCodes() []*string {
	return s.RelationTypeCodes
}

func (s *ClearKgDataRequestClearCommand) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ClearKgDataRequestClearCommand) SetEntityTypeCodes(v []*string) *ClearKgDataRequestClearCommand {
	s.EntityTypeCodes = v
	return s
}

func (s *ClearKgDataRequestClearCommand) SetIsRetry(v bool) *ClearKgDataRequestClearCommand {
	s.IsRetry = &v
	return s
}

func (s *ClearKgDataRequestClearCommand) SetRelationTypeCodes(v []*string) *ClearKgDataRequestClearCommand {
	s.RelationTypeCodes = v
	return s
}

func (s *ClearKgDataRequestClearCommand) SetWorkspaceId(v string) *ClearKgDataRequestClearCommand {
	s.WorkspaceId = &v
	return s
}

func (s *ClearKgDataRequestClearCommand) Validate() error {
	return dara.Validate(s)
}
