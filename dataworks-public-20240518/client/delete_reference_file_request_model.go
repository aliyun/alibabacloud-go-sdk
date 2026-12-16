// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteReferenceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *DeleteReferenceFileRequest
	GetFileName() *string
	SetObjectId(v string) *DeleteReferenceFileRequest
	GetObjectId() *string
	SetProjectId(v int64) *DeleteReferenceFileRequest
	GetProjectId() *int64
}

type DeleteReferenceFileRequest struct {
	// The name of the resource file in the object, excluding the directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// knowledge.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The ID of the associated node or workflow.
	//
	// This parameter is required.
	//
	// example:
	//
	// node-id
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The ID of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 23620
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteReferenceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteReferenceFileRequest) GoString() string {
	return s.String()
}

func (s *DeleteReferenceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *DeleteReferenceFileRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *DeleteReferenceFileRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteReferenceFileRequest) SetFileName(v string) *DeleteReferenceFileRequest {
	s.FileName = &v
	return s
}

func (s *DeleteReferenceFileRequest) SetObjectId(v string) *DeleteReferenceFileRequest {
	s.ObjectId = &v
	return s
}

func (s *DeleteReferenceFileRequest) SetProjectId(v int64) *DeleteReferenceFileRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteReferenceFileRequest) Validate() error {
	return dara.Validate(s)
}
