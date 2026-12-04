// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEntityPortraitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeleted(v bool) *DeleteEntityPortraitResponseBody
	GetDeleted() *bool
	SetDimension(v string) *DeleteEntityPortraitResponseBody
	GetDimension() *string
	SetWorkspace(v string) *DeleteEntityPortraitResponseBody
	GetWorkspace() *string
}

type DeleteEntityPortraitResponseBody struct {
	// Indicates whether the document is deleted.
	//
	// example:
	//
	// true
	Deleted *bool `json:"deleted,omitempty" xml:"deleted,omitempty"`
	// The cognitive dimension identifier.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteEntityPortraitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteEntityPortraitResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteEntityPortraitResponseBody) GetDeleted() *bool {
	return s.Deleted
}

func (s *DeleteEntityPortraitResponseBody) GetDimension() *string {
	return s.Dimension
}

func (s *DeleteEntityPortraitResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteEntityPortraitResponseBody) SetDeleted(v bool) *DeleteEntityPortraitResponseBody {
	s.Deleted = &v
	return s
}

func (s *DeleteEntityPortraitResponseBody) SetDimension(v string) *DeleteEntityPortraitResponseBody {
	s.Dimension = &v
	return s
}

func (s *DeleteEntityPortraitResponseBody) SetWorkspace(v string) *DeleteEntityPortraitResponseBody {
	s.Workspace = &v
	return s
}

func (s *DeleteEntityPortraitResponseBody) Validate() error {
	return dara.Validate(s)
}
