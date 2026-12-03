// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConflict interface {
	dara.Model
	String() string
	GoString() string
	SetConflictContent(v string) *Conflict
	GetConflictContent() *string
	SetPath(v string) *Conflict
	GetPath() *string
}

type Conflict struct {
	// The content of the conflict file.
	//
	// example:
	//
	// SELECT id, name FROM source_table
	ConflictContent *string `json:"conflictContent,omitempty" xml:"conflictContent,omitempty"`
	// The path of the conflict file.
	//
	// example:
	//
	// sql/my_job.sql
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s Conflict) String() string {
	return dara.Prettify(s)
}

func (s Conflict) GoString() string {
	return s.String()
}

func (s *Conflict) GetConflictContent() *string {
	return s.ConflictContent
}

func (s *Conflict) GetPath() *string {
	return s.Path
}

func (s *Conflict) SetConflictContent(v string) *Conflict {
	s.ConflictContent = &v
	return s
}

func (s *Conflict) SetPath(v string) *Conflict {
	s.Path = &v
	return s
}

func (s *Conflict) Validate() error {
	return dara.Validate(s)
}
