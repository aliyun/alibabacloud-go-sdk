// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWriteEntityPortraitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDimension(v string) *WriteEntityPortraitResponseBody
	GetDimension() *string
	SetKind(v string) *WriteEntityPortraitResponseBody
	GetKind() *string
	SetWorkspace(v string) *WriteEntityPortraitResponseBody
	GetWorkspace() *string
}

type WriteEntityPortraitResponseBody struct {
	// The cognitive dimension identifier.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The material type.
	//
	// example:
	//
	// inspection
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s WriteEntityPortraitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s WriteEntityPortraitResponseBody) GoString() string {
	return s.String()
}

func (s *WriteEntityPortraitResponseBody) GetDimension() *string {
	return s.Dimension
}

func (s *WriteEntityPortraitResponseBody) GetKind() *string {
	return s.Kind
}

func (s *WriteEntityPortraitResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *WriteEntityPortraitResponseBody) SetDimension(v string) *WriteEntityPortraitResponseBody {
	s.Dimension = &v
	return s
}

func (s *WriteEntityPortraitResponseBody) SetKind(v string) *WriteEntityPortraitResponseBody {
	s.Kind = &v
	return s
}

func (s *WriteEntityPortraitResponseBody) SetWorkspace(v string) *WriteEntityPortraitResponseBody {
	s.Workspace = &v
	return s
}

func (s *WriteEntityPortraitResponseBody) Validate() error {
	return dara.Validate(s)
}
