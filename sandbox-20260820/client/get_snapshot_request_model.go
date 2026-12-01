// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSnapshotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTeamID(v string) *GetSnapshotRequest
	GetTeamID() *string
}

type GetSnapshotRequest struct {
	// The ID of the team to which the snapshot belongs. This parameter is required. If this parameter is not specified, the API returns a 400 error.
	//
	// example:
	//
	// team-0123456789abcdef
	TeamID *string `json:"teamID,omitempty" xml:"teamID,omitempty"`
}

func (s GetSnapshotRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSnapshotRequest) GoString() string {
	return s.String()
}

func (s *GetSnapshotRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *GetSnapshotRequest) SetTeamID(v string) *GetSnapshotRequest {
	s.TeamID = &v
	return s
}

func (s *GetSnapshotRequest) Validate() error {
	return dara.Validate(s)
}
