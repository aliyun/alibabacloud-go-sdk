// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetContextDatabaseSyncRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRunId(v string) *GetContextDatabaseSyncRunRequest
	GetRunId() *string
	SetWorkspaceId(v string) *GetContextDatabaseSyncRunRequest
	GetWorkspaceId() *string
}

type GetContextDatabaseSyncRunRequest struct {
	// The run ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetContextDatabaseSyncRunRequest) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncRunRequest) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncRunRequest) GetRunId() *string {
	return s.RunId
}

func (s *GetContextDatabaseSyncRunRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetContextDatabaseSyncRunRequest) SetRunId(v string) *GetContextDatabaseSyncRunRequest {
	s.RunId = &v
	return s
}

func (s *GetContextDatabaseSyncRunRequest) SetWorkspaceId(v string) *GetContextDatabaseSyncRunRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetContextDatabaseSyncRunRequest) Validate() error {
	return dara.Validate(s)
}
