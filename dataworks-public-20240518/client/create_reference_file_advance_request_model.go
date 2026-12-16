// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iCreateReferenceFileAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateReferenceFileAdvanceRequest
	GetClientToken() *string
	SetFileName(v string) *CreateReferenceFileAdvanceRequest
	GetFileName() *string
	SetObjectId(v string) *CreateReferenceFileAdvanceRequest
	GetObjectId() *string
	SetProjectId(v int64) *CreateReferenceFileAdvanceRequest
	GetProjectId() *int64
	SetResourceFileObject(v io.Reader) *CreateReferenceFileAdvanceRequest
	GetResourceFileObject() io.Reader
}

type CreateReferenceFileAdvanceRequest struct {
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
	ResourceFileObject io.Reader `json:"ResourceFile,omitempty" xml:"ResourceFile,omitempty"`
}

func (s CreateReferenceFileAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateReferenceFileAdvanceRequest) GoString() string {
	return s.String()
}

func (s *CreateReferenceFileAdvanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateReferenceFileAdvanceRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateReferenceFileAdvanceRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *CreateReferenceFileAdvanceRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateReferenceFileAdvanceRequest) GetResourceFileObject() io.Reader {
	return s.ResourceFileObject
}

func (s *CreateReferenceFileAdvanceRequest) SetClientToken(v string) *CreateReferenceFileAdvanceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateReferenceFileAdvanceRequest) SetFileName(v string) *CreateReferenceFileAdvanceRequest {
	s.FileName = &v
	return s
}

func (s *CreateReferenceFileAdvanceRequest) SetObjectId(v string) *CreateReferenceFileAdvanceRequest {
	s.ObjectId = &v
	return s
}

func (s *CreateReferenceFileAdvanceRequest) SetProjectId(v int64) *CreateReferenceFileAdvanceRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateReferenceFileAdvanceRequest) SetResourceFileObject(v io.Reader) *CreateReferenceFileAdvanceRequest {
	s.ResourceFileObject = v
	return s
}

func (s *CreateReferenceFileAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
