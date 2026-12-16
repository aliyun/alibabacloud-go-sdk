// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReferenceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *GetReferenceFileRequest
	GetFileName() *string
	SetObjectId(v string) *GetReferenceFileRequest
	GetObjectId() *string
	SetProjectId(v int64) *GetReferenceFileRequest
	GetProjectId() *int64
}

type GetReferenceFileRequest struct {
	// The name of the reference file within the object, excluding the directory path.
	//
	// This parameter is required.
	//
	// example:
	//
	// knowledge.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The ID of the node or workflow.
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

func (s GetReferenceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s GetReferenceFileRequest) GoString() string {
	return s.String()
}

func (s *GetReferenceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *GetReferenceFileRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetReferenceFileRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetReferenceFileRequest) SetFileName(v string) *GetReferenceFileRequest {
	s.FileName = &v
	return s
}

func (s *GetReferenceFileRequest) SetObjectId(v string) *GetReferenceFileRequest {
	s.ObjectId = &v
	return s
}

func (s *GetReferenceFileRequest) SetProjectId(v int64) *GetReferenceFileRequest {
	s.ProjectId = &v
	return s
}

func (s *GetReferenceFileRequest) Validate() error {
	return dara.Validate(s)
}
