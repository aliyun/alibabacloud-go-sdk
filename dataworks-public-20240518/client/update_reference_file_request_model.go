// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateReferenceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *UpdateReferenceFileRequest
	GetFileName() *string
	SetObjectId(v string) *UpdateReferenceFileRequest
	GetObjectId() *string
	SetProjectId(v int64) *UpdateReferenceFileRequest
	GetProjectId() *int64
	SetResourceFile(v string) *UpdateReferenceFileRequest
	GetResourceFile() *string
}

type UpdateReferenceFileRequest struct {
	// The name of the resource file in the object, excluding the directory path.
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
	// The resource file. The file is uploaded by using POP file transfer. The maximum size is 10 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/knowledge.md
	ResourceFile *string `json:"ResourceFile,omitempty" xml:"ResourceFile,omitempty"`
}

func (s UpdateReferenceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateReferenceFileRequest) GoString() string {
	return s.String()
}

func (s *UpdateReferenceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *UpdateReferenceFileRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *UpdateReferenceFileRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateReferenceFileRequest) GetResourceFile() *string {
	return s.ResourceFile
}

func (s *UpdateReferenceFileRequest) SetFileName(v string) *UpdateReferenceFileRequest {
	s.FileName = &v
	return s
}

func (s *UpdateReferenceFileRequest) SetObjectId(v string) *UpdateReferenceFileRequest {
	s.ObjectId = &v
	return s
}

func (s *UpdateReferenceFileRequest) SetProjectId(v int64) *UpdateReferenceFileRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateReferenceFileRequest) SetResourceFile(v string) *UpdateReferenceFileRequest {
	s.ResourceFile = &v
	return s
}

func (s *UpdateReferenceFileRequest) Validate() error {
	return dara.Validate(s)
}
