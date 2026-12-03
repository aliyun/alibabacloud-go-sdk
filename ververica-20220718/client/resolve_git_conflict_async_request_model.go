// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveGitConflictAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConflicts(v []*Conflict) *ResolveGitConflictAsyncRequest
	GetConflicts() []*Conflict
	SetLatestCommitId(v string) *ResolveGitConflictAsyncRequest
	GetLatestCommitId() *string
}

type ResolveGitConflictAsyncRequest struct {
	// The list of conflicting files. The list must include the resolved file content.
	//
	// This parameter is required.
	Conflicts []*Conflict `json:"conflicts,omitempty" xml:"conflicts,omitempty" type:"Repeated"`
	// The latest commit ID returned in the pull result.
	//
	// This parameter is required.
	//
	// example:
	//
	// a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8****
	LatestCommitId *string `json:"latestCommitId,omitempty" xml:"latestCommitId,omitempty"`
}

func (s ResolveGitConflictAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s ResolveGitConflictAsyncRequest) GoString() string {
	return s.String()
}

func (s *ResolveGitConflictAsyncRequest) GetConflicts() []*Conflict {
	return s.Conflicts
}

func (s *ResolveGitConflictAsyncRequest) GetLatestCommitId() *string {
	return s.LatestCommitId
}

func (s *ResolveGitConflictAsyncRequest) SetConflicts(v []*Conflict) *ResolveGitConflictAsyncRequest {
	s.Conflicts = v
	return s
}

func (s *ResolveGitConflictAsyncRequest) SetLatestCommitId(v string) *ResolveGitConflictAsyncRequest {
	s.LatestCommitId = &v
	return s
}

func (s *ResolveGitConflictAsyncRequest) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
