// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSnapshotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTeamID(v string) *DeleteSnapshotRequest
	GetTeamID() *string
}

type DeleteSnapshotRequest struct {
	// The ID of the team to which the snapshot belongs. This parameter is required. If it is missing, the API returns a 400 error.
	//
	// example:
	//
	// team-0123456789abcdef
	TeamID *string `json:"teamID,omitempty" xml:"teamID,omitempty"`
}

func (s DeleteSnapshotRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSnapshotRequest) GoString() string {
	return s.String()
}

func (s *DeleteSnapshotRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *DeleteSnapshotRequest) SetTeamID(v string) *DeleteSnapshotRequest {
	s.TeamID = &v
	return s
}

func (s *DeleteSnapshotRequest) Validate() error {
	return dara.Validate(s)
}
