// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFinishAttachmentsUploadTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileExtension(v string) *FinishAttachmentsUploadTaskRequest
	GetFileExtension() *string
	SetSourceName(v string) *FinishAttachmentsUploadTaskRequest
	GetSourceName() *string
	SetWorkspacePath(v string) *FinishAttachmentsUploadTaskRequest
	GetWorkspacePath() *string
}

type FinishAttachmentsUploadTaskRequest struct {
	// The lowercase file name extension without a leading dot. This value must be the same as the one specified when the upload task is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// md
	FileExtension *string `json:"fileExtension,omitempty" xml:"fileExtension,omitempty"`
	// The original file name. Include the file extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// report.md
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
	// The relative path of the file in the session workspace. This value must be the same as the workspacePath returned when the upload task is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// source/att_12345678.md
	WorkspacePath *string `json:"workspacePath,omitempty" xml:"workspacePath,omitempty"`
}

func (s FinishAttachmentsUploadTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s FinishAttachmentsUploadTaskRequest) GoString() string {
	return s.String()
}

func (s *FinishAttachmentsUploadTaskRequest) GetFileExtension() *string {
	return s.FileExtension
}

func (s *FinishAttachmentsUploadTaskRequest) GetSourceName() *string {
	return s.SourceName
}

func (s *FinishAttachmentsUploadTaskRequest) GetWorkspacePath() *string {
	return s.WorkspacePath
}

func (s *FinishAttachmentsUploadTaskRequest) SetFileExtension(v string) *FinishAttachmentsUploadTaskRequest {
	s.FileExtension = &v
	return s
}

func (s *FinishAttachmentsUploadTaskRequest) SetSourceName(v string) *FinishAttachmentsUploadTaskRequest {
	s.SourceName = &v
	return s
}

func (s *FinishAttachmentsUploadTaskRequest) SetWorkspacePath(v string) *FinishAttachmentsUploadTaskRequest {
	s.WorkspacePath = &v
	return s
}

func (s *FinishAttachmentsUploadTaskRequest) Validate() error {
	return dara.Validate(s)
}
