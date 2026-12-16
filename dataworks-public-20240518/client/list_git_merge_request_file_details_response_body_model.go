// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestFileDetailsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFileDetails(v []*ListGitMergeRequestFileDetailsResponseBodyFileDetails) *ListGitMergeRequestFileDetailsResponseBody
	GetFileDetails() []*ListGitMergeRequestFileDetailsResponseBodyFileDetails
	SetRequestId(v string) *ListGitMergeRequestFileDetailsResponseBody
	GetRequestId() *string
}

type ListGitMergeRequestFileDetailsResponseBody struct {
	// The details of the source and target files. The order is the same as that of the input parameters.
	//
	// example:
	//
	// example
	FileDetails []*ListGitMergeRequestFileDetailsResponseBodyFileDetails `json:"FileDetails,omitempty" xml:"FileDetails,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGitMergeRequestFileDetailsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsResponseBody) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsResponseBody) GetFileDetails() []*ListGitMergeRequestFileDetailsResponseBodyFileDetails {
	return s.FileDetails
}

func (s *ListGitMergeRequestFileDetailsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGitMergeRequestFileDetailsResponseBody) SetFileDetails(v []*ListGitMergeRequestFileDetailsResponseBodyFileDetails) *ListGitMergeRequestFileDetailsResponseBody {
	s.FileDetails = v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBody) SetRequestId(v string) *ListGitMergeRequestFileDetailsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBody) Validate() error {
	if s.FileDetails != nil {
		for _, item := range s.FileDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitMergeRequestFileDetailsResponseBodyFileDetails struct {
	// The logical identifier of the object.
	//
	// example:
	//
	// example
	LogicalName *string `json:"LogicalName,omitempty" xml:"LogicalName,omitempty"`
	// The UUID of the object. This value may be empty.
	//
	// example:
	//
	// example
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The source file. This value is empty when the file is deleted.
	//
	// example:
	//
	// example
	SourceFile *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile `json:"SourceFile,omitempty" xml:"SourceFile,omitempty" type:"Struct"`
	// The target file. This value is empty when the file is newly added.
	//
	// example:
	//
	// example
	TargetFile *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile `json:"TargetFile,omitempty" xml:"TargetFile,omitempty" type:"Struct"`
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetails) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetails) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) GetLogicalName() *string {
	return s.LogicalName
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) GetSourceFile() *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	return s.SourceFile
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) GetTargetFile() *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	return s.TargetFile
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) SetLogicalName(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetails {
	s.LogicalName = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) SetObjectId(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetails {
	s.ObjectId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) SetSourceFile(v *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) *ListGitMergeRequestFileDetailsResponseBodyFileDetails {
	s.SourceFile = v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) SetTargetFile(v *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) *ListGitMergeRequestFileDetailsResponseBodyFileDetails {
	s.TargetFile = v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetails) Validate() error {
	if s.SourceFile != nil {
		if err := s.SourceFile.Validate(); err != nil {
			return err
		}
	}
	if s.TargetFile != nil {
		if err := s.TargetFile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile struct {
	// The email address of the author.
	//
	// example:
	//
	// example
	AuthorEmail *string `json:"AuthorEmail,omitempty" xml:"AuthorEmail,omitempty"`
	// The name of the author.
	//
	// example:
	//
	// example
	AuthorName *string `json:"AuthorName,omitempty" xml:"AuthorName,omitempty"`
	// The ID of the last commit that modified the file.
	//
	// example:
	//
	// example
	CommitId *string `json:"CommitId,omitempty" xml:"CommitId,omitempty"`
	// The commit message.
	//
	// example:
	//
	// example
	CommitMessage *string `json:"CommitMessage,omitempty" xml:"CommitMessage,omitempty"`
	// The commit time in milliseconds.
	//
	// example:
	//
	// 1
	CommittedTime *int64 `json:"CommittedTime,omitempty" xml:"CommittedTime,omitempty"`
	// The script content. This value may be empty.
	//
	// example:
	//
	// example
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The path of the file.
	//
	// example:
	//
	// example
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The FlowSpec JSON text.
	//
	// example:
	//
	// example
	Spec *string `json:"Spec,omitempty" xml:"Spec,omitempty"`
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetAuthorEmail() *string {
	return s.AuthorEmail
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetAuthorName() *string {
	return s.AuthorName
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetCommitId() *string {
	return s.CommitId
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetCommittedTime() *int64 {
	return s.CommittedTime
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetContent() *string {
	return s.Content
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetPath() *string {
	return s.Path
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) GetSpec() *string {
	return s.Spec
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetAuthorEmail(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.AuthorEmail = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetAuthorName(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.AuthorName = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetCommitId(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.CommitId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetCommitMessage(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.CommitMessage = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetCommittedTime(v int64) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.CommittedTime = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetContent(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.Content = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetPath(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.Path = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) SetSpec(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile {
	s.Spec = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsSourceFile) Validate() error {
	return dara.Validate(s)
}

type ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile struct {
	// The email address of the author.
	//
	// example:
	//
	// example
	AuthorEmail *string `json:"AuthorEmail,omitempty" xml:"AuthorEmail,omitempty"`
	// The name of the author.
	//
	// example:
	//
	// example
	AuthorName *string `json:"AuthorName,omitempty" xml:"AuthorName,omitempty"`
	// The ID of the last commit that modified the file.
	//
	// example:
	//
	// example
	CommitId *string `json:"CommitId,omitempty" xml:"CommitId,omitempty"`
	// The commit message.
	//
	// example:
	//
	// example
	CommitMessage *string `json:"CommitMessage,omitempty" xml:"CommitMessage,omitempty"`
	// The commit time in milliseconds.
	//
	// example:
	//
	// 1
	CommittedTime *int64 `json:"CommittedTime,omitempty" xml:"CommittedTime,omitempty"`
	// The script content. This value may be empty.
	//
	// example:
	//
	// example
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The path of the file.
	//
	// example:
	//
	// example
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The FlowSpec JSON text.
	//
	// example:
	//
	// example
	Spec *string `json:"Spec,omitempty" xml:"Spec,omitempty"`
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetAuthorEmail() *string {
	return s.AuthorEmail
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetAuthorName() *string {
	return s.AuthorName
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetCommitId() *string {
	return s.CommitId
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetCommittedTime() *int64 {
	return s.CommittedTime
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetContent() *string {
	return s.Content
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetPath() *string {
	return s.Path
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) GetSpec() *string {
	return s.Spec
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetAuthorEmail(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.AuthorEmail = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetAuthorName(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.AuthorName = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetCommitId(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.CommitId = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetCommitMessage(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.CommitMessage = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetCommittedTime(v int64) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.CommittedTime = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetContent(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.Content = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetPath(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.Path = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) SetSpec(v string) *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile {
	s.Spec = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponseBodyFileDetailsTargetFile) Validate() error {
	return dara.Validate(s)
}
