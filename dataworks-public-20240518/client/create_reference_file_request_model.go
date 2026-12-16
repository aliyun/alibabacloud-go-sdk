// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateReferenceFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateReferenceFileRequest
	GetClientToken() *string
	SetFileName(v string) *CreateReferenceFileRequest
	GetFileName() *string
	SetObjectId(v string) *CreateReferenceFileRequest
	GetObjectId() *string
	SetProjectId(v int64) *CreateReferenceFileRequest
	GetProjectId() *int64
	SetResourceFile(v string) *CreateReferenceFileRequest
	GetResourceFile() *string
}

type CreateReferenceFileRequest struct {
	// The client request identifier.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The name of the reference file in the object, excluding the directory.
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
	// The reference file. The file is uploaded by using POP file transfer. The maximum size is 10 MiB.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/knowledge.md
	ResourceFile *string `json:"ResourceFile,omitempty" xml:"ResourceFile,omitempty"`
}

func (s CreateReferenceFileRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateReferenceFileRequest) GoString() string {
	return s.String()
}

func (s *CreateReferenceFileRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateReferenceFileRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateReferenceFileRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *CreateReferenceFileRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateReferenceFileRequest) GetResourceFile() *string {
	return s.ResourceFile
}

func (s *CreateReferenceFileRequest) SetClientToken(v string) *CreateReferenceFileRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateReferenceFileRequest) SetFileName(v string) *CreateReferenceFileRequest {
	s.FileName = &v
	return s
}

func (s *CreateReferenceFileRequest) SetObjectId(v string) *CreateReferenceFileRequest {
	s.ObjectId = &v
	return s
}

func (s *CreateReferenceFileRequest) SetProjectId(v int64) *CreateReferenceFileRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateReferenceFileRequest) SetResourceFile(v string) *CreateReferenceFileRequest {
	s.ResourceFile = &v
	return s
}

func (s *CreateReferenceFileRequest) Validate() error {
	return dara.Validate(s)
}
