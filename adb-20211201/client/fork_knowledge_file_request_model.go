// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForkKnowledgeFileRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *ForkKnowledgeFileRequest
	GetDBClusterId() *string
	SetFileId(v string) *ForkKnowledgeFileRequest
	GetFileId() *string
	SetFileLocation(v string) *ForkKnowledgeFileRequest
	GetFileLocation() *string
	SetTags(v string) *ForkKnowledgeFileRequest
	GetTags() *string
	SetUploadUser(v string) *ForkKnowledgeFileRequest
	GetUploadUser() *string
}

type ForkKnowledgeFileRequest struct {
	// The ID of the ADB instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp19aaaaaa****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The ID of the knowledge base file. You must specify either FileId or FileLocation, but not both. The value must be a decimal positive integer string without leading zeros, ranging from 1 to 9223372036854775807.
	//
	// example:
	//
	// 123
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The location of a single file in the knowledge base. You must specify either FileLocation or FileId, but not both. You cannot specify a directory. The location must uniquely identify an existing file.
	//
	// example:
	//
	// oss://bucket/doc.pdf
	FileLocation *string `json:"FileLocation,omitempty" xml:"FileLocation,omitempty"`
	// The initial business tags for the new record. Use a JSON object or a JSON string of an array of tag_key/tag_value objects. If this parameter is omitted, the source tags are not inherited.
	//
	// example:
	//
	// {"biz.game":"yys"}
	Tags *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The initial authorized user for the new record. You can pass a single user identifier or a JSON string of a user array. If this parameter is omitted, no initial user authorization is granted, and the source authorization is not inherited.
	//
	// example:
	//
	// ["alice","bob"]
	UploadUser *string `json:"UploadUser,omitempty" xml:"UploadUser,omitempty"`
}

func (s ForkKnowledgeFileRequest) String() string {
	return dara.Prettify(s)
}

func (s ForkKnowledgeFileRequest) GoString() string {
	return s.String()
}

func (s *ForkKnowledgeFileRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ForkKnowledgeFileRequest) GetFileId() *string {
	return s.FileId
}

func (s *ForkKnowledgeFileRequest) GetFileLocation() *string {
	return s.FileLocation
}

func (s *ForkKnowledgeFileRequest) GetTags() *string {
	return s.Tags
}

func (s *ForkKnowledgeFileRequest) GetUploadUser() *string {
	return s.UploadUser
}

func (s *ForkKnowledgeFileRequest) SetDBClusterId(v string) *ForkKnowledgeFileRequest {
	s.DBClusterId = &v
	return s
}

func (s *ForkKnowledgeFileRequest) SetFileId(v string) *ForkKnowledgeFileRequest {
	s.FileId = &v
	return s
}

func (s *ForkKnowledgeFileRequest) SetFileLocation(v string) *ForkKnowledgeFileRequest {
	s.FileLocation = &v
	return s
}

func (s *ForkKnowledgeFileRequest) SetTags(v string) *ForkKnowledgeFileRequest {
	s.Tags = &v
	return s
}

func (s *ForkKnowledgeFileRequest) SetUploadUser(v string) *ForkKnowledgeFileRequest {
	s.UploadUser = &v
	return s
}

func (s *ForkKnowledgeFileRequest) Validate() error {
	return dara.Validate(s)
}
