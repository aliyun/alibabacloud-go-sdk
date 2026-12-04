// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetContextDatabaseSyncConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectionId(v string) *GetContextDatabaseSyncConnectionRequest
	GetConnectionId() *string
	SetWorkspaceId(v string) *GetContextDatabaseSyncConnectionRequest
	GetWorkspaceId() *string
}

type GetContextDatabaseSyncConnectionRequest struct {
	// The connection ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	ConnectionId *string `json:"ConnectionId,omitempty" xml:"ConnectionId,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetContextDatabaseSyncConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncConnectionRequest) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncConnectionRequest) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *GetContextDatabaseSyncConnectionRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetContextDatabaseSyncConnectionRequest) SetConnectionId(v string) *GetContextDatabaseSyncConnectionRequest {
	s.ConnectionId = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionRequest) SetWorkspaceId(v string) *GetContextDatabaseSyncConnectionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetContextDatabaseSyncConnectionRequest) Validate() error {
	return dara.Validate(s)
}
