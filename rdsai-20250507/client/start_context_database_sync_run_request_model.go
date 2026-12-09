// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartContextDatabaseSyncRunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *StartContextDatabaseSyncRunRequest
	GetClientToken() *string
	SetDryRun(v bool) *StartContextDatabaseSyncRunRequest
	GetDryRun() *bool
	SetForce(v bool) *StartContextDatabaseSyncRunRequest
	GetForce() *bool
	SetJobId(v string) *StartContextDatabaseSyncRunRequest
	GetJobId() *string
	SetWorkspaceId(v string) *StartContextDatabaseSyncRunRequest
	GetWorkspaceId() *string
}

type StartContextDatabaseSyncRunRequest struct {
	// The idempotence token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether the run is a dry run.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to force a resynchronization. Default value: false. If set to true, the system skips the change comparison between the source document and the local synchronization snapshot, and re-exports and uploads writable documents, which consumes the export quota of the source platform. The knowledge base document status check is not skipped. This parameter takes effect only for the current run. Retries of failed runs do not inherit this flag. This parameter has no actual effect when DryRun is set to true. This parameter is involved in idempotence verification. Changing the Force value for the same ClientToken returns an idempotence conflict error.
	Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
	// The job ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s StartContextDatabaseSyncRunRequest) String() string {
	return dara.Prettify(s)
}

func (s StartContextDatabaseSyncRunRequest) GoString() string {
	return s.String()
}

func (s *StartContextDatabaseSyncRunRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *StartContextDatabaseSyncRunRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *StartContextDatabaseSyncRunRequest) GetForce() *bool {
	return s.Force
}

func (s *StartContextDatabaseSyncRunRequest) GetJobId() *string {
	return s.JobId
}

func (s *StartContextDatabaseSyncRunRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *StartContextDatabaseSyncRunRequest) SetClientToken(v string) *StartContextDatabaseSyncRunRequest {
	s.ClientToken = &v
	return s
}

func (s *StartContextDatabaseSyncRunRequest) SetDryRun(v bool) *StartContextDatabaseSyncRunRequest {
	s.DryRun = &v
	return s
}

func (s *StartContextDatabaseSyncRunRequest) SetForce(v bool) *StartContextDatabaseSyncRunRequest {
	s.Force = &v
	return s
}

func (s *StartContextDatabaseSyncRunRequest) SetJobId(v string) *StartContextDatabaseSyncRunRequest {
	s.JobId = &v
	return s
}

func (s *StartContextDatabaseSyncRunRequest) SetWorkspaceId(v string) *StartContextDatabaseSyncRunRequest {
	s.WorkspaceId = &v
	return s
}

func (s *StartContextDatabaseSyncRunRequest) Validate() error {
	return dara.Validate(s)
}
