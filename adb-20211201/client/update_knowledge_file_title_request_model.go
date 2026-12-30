// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeFileTitleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *UpdateKnowledgeFileTitleRequest
	GetDBClusterId() *string
	SetFileId(v string) *UpdateKnowledgeFileTitleRequest
	GetFileId() *string
	SetFileLocation(v string) *UpdateKnowledgeFileTitleRequest
	GetFileLocation() *string
	SetTitle(v string) *UpdateKnowledgeFileTitleRequest
	GetTitle() *string
}

type UpdateKnowledgeFileTitleRequest struct {
	// The database cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp19aaaaaa****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The file ID. Specify either FileId or FileLocation. You cannot specify both or neither. When you perform operations based on file search results, pass the matched_file_id value.
	//
	// example:
	//
	// 123
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The address of the knowledge base document. Specify either FileLocation or FileId. You cannot specify both or neither.
	//
	// example:
	//
	// oss://bucket/doc.pdf
	FileLocation *string `json:"FileLocation,omitempty" xml:"FileLocation,omitempty"`
	// The file title. This parameter is required. Pass a string to set a custom title. The case of the input is preserved when saved. Pass JSON null to clear the custom title and restore the URL-decoded file name of the record. The title must be 1 to 255 characters in length after leading and trailing spaces are removed. Control characters and line breaks are not allowed. The file name extension can be omitted. If provided, it must match the original file name extension, ignoring case. Version numbers such as V2.0 are not considered file name extensions.
	//
	// This parameter is required.
	//
	// example:
	//
	// Legend game delivery details
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateKnowledgeFileTitleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeFileTitleRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeFileTitleRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *UpdateKnowledgeFileTitleRequest) GetFileId() *string {
	return s.FileId
}

func (s *UpdateKnowledgeFileTitleRequest) GetFileLocation() *string {
	return s.FileLocation
}

func (s *UpdateKnowledgeFileTitleRequest) GetTitle() *string {
	return s.Title
}

func (s *UpdateKnowledgeFileTitleRequest) SetDBClusterId(v string) *UpdateKnowledgeFileTitleRequest {
	s.DBClusterId = &v
	return s
}

func (s *UpdateKnowledgeFileTitleRequest) SetFileId(v string) *UpdateKnowledgeFileTitleRequest {
	s.FileId = &v
	return s
}

func (s *UpdateKnowledgeFileTitleRequest) SetFileLocation(v string) *UpdateKnowledgeFileTitleRequest {
	s.FileLocation = &v
	return s
}

func (s *UpdateKnowledgeFileTitleRequest) SetTitle(v string) *UpdateKnowledgeFileTitleRequest {
	s.Title = &v
	return s
}

func (s *UpdateKnowledgeFileTitleRequest) Validate() error {
	return dara.Validate(s)
}
