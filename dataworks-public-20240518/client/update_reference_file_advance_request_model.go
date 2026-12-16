// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
	"io"
)

type iUpdateReferenceFileAdvanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileName(v string) *UpdateReferenceFileAdvanceRequest
	GetFileName() *string
	SetObjectId(v string) *UpdateReferenceFileAdvanceRequest
	GetObjectId() *string
	SetProjectId(v int64) *UpdateReferenceFileAdvanceRequest
	GetProjectId() *int64
	SetResourceFileObject(v io.Reader) *UpdateReferenceFileAdvanceRequest
	GetResourceFileObject() io.Reader
}

type UpdateReferenceFileAdvanceRequest struct {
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
	ResourceFileObject io.Reader `json:"ResourceFile,omitempty" xml:"ResourceFile,omitempty"`
}

func (s UpdateReferenceFileAdvanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateReferenceFileAdvanceRequest) GoString() string {
	return s.String()
}

func (s *UpdateReferenceFileAdvanceRequest) GetFileName() *string {
	return s.FileName
}

func (s *UpdateReferenceFileAdvanceRequest) GetObjectId() *string {
	return s.ObjectId
}

func (s *UpdateReferenceFileAdvanceRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateReferenceFileAdvanceRequest) GetResourceFileObject() io.Reader {
	return s.ResourceFileObject
}

func (s *UpdateReferenceFileAdvanceRequest) SetFileName(v string) *UpdateReferenceFileAdvanceRequest {
	s.FileName = &v
	return s
}

func (s *UpdateReferenceFileAdvanceRequest) SetObjectId(v string) *UpdateReferenceFileAdvanceRequest {
	s.ObjectId = &v
	return s
}

func (s *UpdateReferenceFileAdvanceRequest) SetProjectId(v int64) *UpdateReferenceFileAdvanceRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateReferenceFileAdvanceRequest) SetResourceFileObject(v io.Reader) *UpdateReferenceFileAdvanceRequest {
	s.ResourceFileObject = v
	return s
}

func (s *UpdateReferenceFileAdvanceRequest) Validate() error {
	return dara.Validate(s)
}
