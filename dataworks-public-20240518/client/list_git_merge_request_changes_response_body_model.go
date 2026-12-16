// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestChangesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListGitMergeRequestChangesResponseBodyPagingInfo) *ListGitMergeRequestChangesResponseBody
	GetPagingInfo() *ListGitMergeRequestChangesResponseBodyPagingInfo
	SetRequestId(v string) *ListGitMergeRequestChangesResponseBody
	GetRequestId() *string
}

type ListGitMergeRequestChangesResponseBody struct {
	// The paging information.
	//
	// example:
	//
	// example
	PagingInfo *ListGitMergeRequestChangesResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGitMergeRequestChangesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestChangesResponseBody) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestChangesResponseBody) GetPagingInfo() *ListGitMergeRequestChangesResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListGitMergeRequestChangesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGitMergeRequestChangesResponseBody) SetPagingInfo(v *ListGitMergeRequestChangesResponseBodyPagingInfo) *ListGitMergeRequestChangesResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListGitMergeRequestChangesResponseBody) SetRequestId(v string) *ListGitMergeRequestChangesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGitMergeRequestChangesResponseBodyPagingInfo struct {
	// The list of resources on the current page.
	//
	// example:
	//
	// example
	Changes []*ListGitMergeRequestChangesResponseBodyPagingInfoChanges `json:"Changes,omitempty" xml:"Changes,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListGitMergeRequestChangesResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestChangesResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) GetChanges() []*ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	return s.Changes
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) SetChanges(v []*ListGitMergeRequestChangesResponseBodyPagingInfoChanges) *ListGitMergeRequestChangesResponseBodyPagingInfo {
	s.Changes = v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) SetPageNumber(v int32) *ListGitMergeRequestChangesResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) SetPageSize(v int32) *ListGitMergeRequestChangesResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) SetTotalCount(v int32) *ListGitMergeRequestChangesResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfo) Validate() error {
	if s.Changes != nil {
		for _, item := range s.Changes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitMergeRequestChangesResponseBodyPagingInfoChanges struct {
	// The node command.
	//
	// example:
	//
	// example
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The logical identifier of the object.
	//
	// example:
	//
	// example
	LogicalName *string `json:"LogicalName,omitempty" xml:"LogicalName,omitempty"`
	// The object name after the change.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The UUID of the object. This parameter may be empty.
	//
	// example:
	//
	// example
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The operation type. Valid values: Add, Modify, Delete, and Rename.
	//
	// example:
	//
	// example
	OpType *string `json:"OpType,omitempty" xml:"OpType,omitempty"`
	// The original object name.
	//
	// example:
	//
	// example
	OriginalName *string `json:"OriginalName,omitempty" xml:"OriginalName,omitempty"`
	// The original path.
	//
	// example:
	//
	// example
	OriginalPath *string `json:"OriginalPath,omitempty" xml:"OriginalPath,omitempty"`
	// The path after the change.
	//
	// example:
	//
	// example
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The root directory of the scenario to which the object belongs.
	//
	// example:
	//
	// example
	RootDirectory *string `json:"RootDirectory,omitempty" xml:"RootDirectory,omitempty"`
}

func (s ListGitMergeRequestChangesResponseBodyPagingInfoChanges) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetCommand() *string {
	return s.Command
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetLogicalName() *string {
	return s.LogicalName
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetName() *string {
	return s.Name
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetOpType() *string {
	return s.OpType
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetOriginalName() *string {
	return s.OriginalName
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetOriginalPath() *string {
	return s.OriginalPath
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetPath() *string {
	return s.Path
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) GetRootDirectory() *string {
	return s.RootDirectory
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetCommand(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.Command = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetLogicalName(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.LogicalName = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetName(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.Name = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetObjectId(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.ObjectId = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetOpType(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.OpType = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetOriginalName(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.OriginalName = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetOriginalPath(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.OriginalPath = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetPath(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.Path = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) SetRootDirectory(v string) *ListGitMergeRequestChangesResponseBodyPagingInfoChanges {
	s.RootDirectory = &v
	return s
}

func (s *ListGitMergeRequestChangesResponseBodyPagingInfoChanges) Validate() error {
	return dara.Validate(s)
}
