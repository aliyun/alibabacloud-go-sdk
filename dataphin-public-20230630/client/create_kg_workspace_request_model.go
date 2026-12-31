// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKgWorkspaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateCommand(v *CreateKgWorkspaceRequestCreateCommand) *CreateKgWorkspaceRequest
	GetCreateCommand() *CreateKgWorkspaceRequestCreateCommand
	SetOpTenantId(v int64) *CreateKgWorkspaceRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateKgWorkspaceRequest
	GetOpUserId() *string
}

type CreateKgWorkspaceRequest struct {
	// The request to create a knowledge graph workspace.
	//
	// This parameter is required.
	CreateCommand *CreateKgWorkspaceRequestCreateCommand `json:"CreateCommand,omitempty" xml:"CreateCommand,omitempty" type:"Struct"`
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
}

func (s CreateKgWorkspaceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceRequest) GetCreateCommand() *CreateKgWorkspaceRequestCreateCommand {
	return s.CreateCommand
}

func (s *CreateKgWorkspaceRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateKgWorkspaceRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateKgWorkspaceRequest) SetCreateCommand(v *CreateKgWorkspaceRequestCreateCommand) *CreateKgWorkspaceRequest {
	s.CreateCommand = v
	return s
}

func (s *CreateKgWorkspaceRequest) SetOpTenantId(v int64) *CreateKgWorkspaceRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateKgWorkspaceRequest) SetOpUserId(v string) *CreateKgWorkspaceRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateKgWorkspaceRequest) Validate() error {
	if s.CreateCommand != nil {
		if err := s.CreateCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKgWorkspaceRequestCreateCommand struct {
	// The database name of the referenced graph engine data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// neo4j
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// The description of the knowledge graph workspace.
	//
	// example:
	//
	// Enterprise business relationship knowledge graph workspace
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the referenced graph engine data source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7011001
	DsId *string `json:"DsId,omitempty" xml:"DsId,omitempty"`
	// The type of the referenced graph engine data source. Valid values: NEO4J and LINDORM.
	//
	// This parameter is required.
	//
	// example:
	//
	// NEO4J
	DsType *string `json:"DsType,omitempty" xml:"DsType,omitempty"`
	// The name of the knowledge graph workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// Enterprise knowledge graph
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The referenced embedding model. If this parameter is not specified, no embedding model is configured for the workspace.
	//
	// This parameter is required.
	RefEmbeddingLlm *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm `json:"RefEmbeddingLlm,omitempty" xml:"RefEmbeddingLlm,omitempty" type:"Struct"`
}

func (s CreateKgWorkspaceRequestCreateCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceRequestCreateCommand) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetDbName() *string {
	return s.DbName
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetDsId() *string {
	return s.DsId
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetDsType() *string {
	return s.DsType
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetName() *string {
	return s.Name
}

func (s *CreateKgWorkspaceRequestCreateCommand) GetRefEmbeddingLlm() *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm {
	return s.RefEmbeddingLlm
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetDbName(v string) *CreateKgWorkspaceRequestCreateCommand {
	s.DbName = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetDescription(v string) *CreateKgWorkspaceRequestCreateCommand {
	s.Description = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetDsId(v string) *CreateKgWorkspaceRequestCreateCommand {
	s.DsId = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetDsType(v string) *CreateKgWorkspaceRequestCreateCommand {
	s.DsType = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetName(v string) *CreateKgWorkspaceRequestCreateCommand {
	s.Name = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) SetRefEmbeddingLlm(v *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) *CreateKgWorkspaceRequestCreateCommand {
	s.RefEmbeddingLlm = v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommand) Validate() error {
	if s.RefEmbeddingLlm != nil {
		if err := s.RefEmbeddingLlm.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm struct {
	// The vector dimensions of the embedding model.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1024
	Dimensions *int32 `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The ID of the model.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2001
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The ID of the provider.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1001
	ProviderId *int64 `json:"ProviderId,omitempty" xml:"ProviderId,omitempty"`
}

func (s CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) GetDimensions() *int32 {
	return s.Dimensions
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) GetProviderId() *int64 {
	return s.ProviderId
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) SetDimensions(v int32) *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm {
	s.Dimensions = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) SetModelId(v int64) *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm {
	s.ModelId = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) SetProviderId(v int64) *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm {
	s.ProviderId = &v
	return s
}

func (s *CreateKgWorkspaceRequestCreateCommandRefEmbeddingLlm) Validate() error {
	return dara.Validate(s)
}
